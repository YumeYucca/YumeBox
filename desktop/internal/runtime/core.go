// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/geo"
	"github.com/YumeYucca/YumeBox-Desktop/internal/kernel"
	"github.com/YumeYucca/YumeBox-Desktop/internal/override"
	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"github.com/google/uuid"
)

type Phase string

const (
	Idle     Phase = "已停止"
	Starting Phase = "启动中"
	Running  Phase = "运行中"
	Stopping Phase = "停止中"
	Failed   Phase = "启动失败"
)

type State struct {
	Kernel           string
	Phase            Phase
	AccessMode       string
	Preview          bool
	ProfileID        string
	Generation       uint64
	Started          time.Time
	Endpoint, Secret string
	Mode             string
	Port             int
}

type process struct {
	executable string
	driver     kernel.Driver
	State
	cmd            *exec.Cmd
	done           chan struct{}
	config         []byte
	home           string
	tunnel         platform.Tunnel
	tunnelSettings storage.TunnelSettings
}

type Coordinator struct {
	log          journal
	mu           sync.Mutex
	Root, Assets string
	Compiler     override.Compiler
	Proxy        platform.Proxy
	current      *process
	generation   uint64
}

func New(root, assets string) *Coordinator {
	return &Coordinator{Root: root, Assets: assets, Compiler: override.Compiler{Root: root, Path: binary(assets, "override")}, Proxy: platform.Proxy{Root: root}}
}
func binary(dir, name string) string {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(dir, name)
}
func token() string { b := make([]byte, 32); rand.Read(b); return hex.EncodeToString(b) }
func available(port int) (int, error) {
	socket, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return 0, err
	}
	defer socket.Close()
	return socket.Addr().(*net.TCPAddr).Port, nil
}
func (r *Coordinator) prepareHome(id string) (string, error) {
	if uuid.Validate(id) != nil {
		return "", errors.New("配置 ID 无效")
	}
	dir := filepath.Join(r.Root, "imported", id)
	if err := os.MkdirAll(filepath.Join(dir, "providers"), 0700); err != nil {
		return "", err
	}
	manager := geo.Manager{Root: r.Root, Assets: r.Assets}
	return dir, manager.Stage(dir)
}
func (r *Coordinator) compile(ctx context.Context, p profile.Profile, key string, settings storage.Settings, preview bool, inspection *Inspection) (*process, error) {
	cfg, warnings, err := r.Compiler.Compile(ctx, p, key, preview, settings.DisableOverrides)
	if err != nil {
		return nil, err
	}
	if inspection != nil && !p.Encrypted() {
		inspection.Warnings = warnings
		inspection.Overridden, err = displayConfig(cfg)
		if err != nil {
			return nil, err
		}
	}
	if settings.Network != platform.System && settings.Network != platform.CoreOnly && settings.Network != platform.Tun {
		return nil, errors.New("当前平台缺少所选网络模式的支持")
	}
	if settings.Port < 1 || settings.Port > 65535 {
		return nil, errors.New("混合端口超出范围")
	}
	addr, err := available(0)
	if err != nil {
		return nil, err
	}
	endpoint := "127.0.0.1:" + strconv.Itoa(addr)
	secret := token()
	if err = override.Prepare(cfg, settings.Port, endpoint, secret, preview); err != nil {
		return nil, err
	}
	driver := kernel.DriverFor(settings.Kernel)
	if err = driver.Adapt(cfg, preview); err != nil {
		return nil, err
	}
	access := ""
	if !preview && settings.Network == platform.Tun {
		if driver != kernel.Mihomo {
			return nil, errors.New("请先切换到系统代理或仅运行内核")
		}
		if err := override.ApplyAccess(cfg, settings.AccessMode, settings.AccessList); err != nil {
			return nil, err
		}
		if settings.AccessMode != override.AccessAll {
			access = settings.AccessMode
		}
		if err := platform.ApplyTun(cfg, settings.Tunnel); err != nil {
			return nil, err
		}
		if dns, ok := cfg["dns"].(map[string]any); ok {
			dns["fake-ip-range"] = "198.18.0.1/16"
		}
	}
	home, err := r.prepareHome(p.ID)
	if err != nil {
		return nil, err
	}
	if err = stageProviders(home, p, cfg); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	testCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	executable, err := kernel.Resolve(r.Root, r.Assets, settings.Kernel)
	if err != nil {
		return nil, err
	}
	cmd, release, err := driver.Command(testCtx, executable, home, raw, true)
	if err != nil {
		return nil, err
	}
	defer release()
	if err = cmd.Run(); err != nil {
		if testCtx.Err() != nil {
			return nil, testCtx.Err()
		}
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("找不到所选内核程序")
		}
		return nil, errors.New("内核校验失败，请检查节点、规则与 Provider")
	}
	return &process{driver: driver, executable: executable, State: State{Kernel: settings.Kernel, AccessMode: access, Phase: Starting, ProfileID: p.ID, Preview: preview, Endpoint: "http://" + endpoint, Secret: secret, Port: settings.Port, Mode: settings.Network}, config: raw, home: home, tunnelSettings: settings.Tunnel}, nil
}
func (r *Coordinator) Verify(ctx context.Context, p profile.Profile, key string, cfg storage.Settings) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	proc, err := r.compile(ctx, p, key, cfg, false, nil)
	if err != nil {
		return "", err
	}
	if p.Encrypted() {
		return "AGE · 校验通过，已隐藏解密内容", nil
	}
	var doc map[string]any
	if err = json.Unmarshal(proc.config, &doc); err != nil {
		return "", err
	}
	return displayConfig(doc)
}
func (r *Coordinator) Start(ctx context.Context, p profile.Profile, key string, cfg storage.Settings, preview bool) (State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	old := r.current
	next, err := r.compile(ctx, p, key, cfg, preview, nil)
	if err != nil {
		r.log.record("异常", "运行配置编译或校验失败")
		return r.state(), err
	}
	if ctx.Err() != nil {
		return r.state(), ctx.Err()
	}
	if next.driver == kernel.Mihomo && old != nil && old.Phase == Running && old.ProfileID == p.ID && old.Preview == preview && old.Kernel == cfg.Kernel && old.Mode == cfg.Network && old.Port == cfg.Port && (old.Mode != platform.Tun || old.tunnelSettings == cfg.Tunnel) {
		err = r.reload(ctx, old, next)
		if err != nil {
			r.log.record("异常", "热重载失败")
		} else {
			r.log.record("配置", "热重载完成")
		}
		return r.state(), err
	}
	if old != nil && !preview && (old.Preview || old.Port != cfg.Port) {
		if _, e := available(cfg.Port); e != nil {
			return r.state(), fmt.Errorf("端口 %d 已被占用", cfg.Port)
		}
	}
	if old != nil {
		if err = r.stop(); err != nil {
			return r.state(), err
		}
	}
	if err = r.launch(ctx, next); err != nil {
		r.log.record("异常", "启动内核或应用网络设置失败")
		if old != nil && old.Phase == Running && ctx.Err() == nil {
			restore, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if recovery := r.launch(restore, old); recovery != nil {
				return r.state(), errors.Join(err, fmt.Errorf("恢复失败 · %w", recovery))
			}
		}
		return r.state(), err
	}
	return next.State, nil
}
func (r *Coordinator) launch(ctx context.Context, p *process) error {
	if !p.Preview {
		if _, err := available(p.Port); err != nil {
			return fmt.Errorf("端口 %d 已被占用", p.Port)
		}
	}
	cmd, release, err := p.driver.Command(ctx, p.executable, p.home, p.config, false)
	if err != nil {
		return err
	}
	defer release()
	if !p.Preview && p.Mode == platform.Tun {
		lease, err := platform.OpenTun(ctx, r.Assets, p.tunnelSettings)
		if err != nil {
			return err
		}
		p.tunnel = lease
		lease.Attach(cmd)
		defer func() {
			if r.current != p {
				_ = p.closeTunnel()
			}
		}()
	}
	attach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan struct{})
	p.cmd = cmd
	p.done = done
	go func() { _ = cmd.Wait(); close(done) }()
	if err := p.ready(ctx); err != nil {
		p.terminate()
		return err
	}
	if p.tunnel != nil {
		if err := p.tunnel.Activate(ctx, cmd.Process.Pid); err != nil {
			p.terminate()
			return err
		}
	}
	if !p.Preview && p.Mode == platform.System {
		if err := r.Proxy.Apply(ctx, p.Port); err != nil {
			p.terminate()
			return err
		}
	}
	r.generation++
	p.Generation = r.generation
	p.Started = time.Now()
	p.Phase = Running
	r.current = p
	if p.Preview {
		r.log.record("内核", "预览就绪")
	} else {
		r.log.record("内核", kernel.Label(p.Kernel)+" 已启动 · "+p.Mode)
	}
	var helperDone <-chan struct{}
	if p.tunnel != nil {
		helperDone = p.tunnel.Done()
	}
	go r.observe(p, done, helperDone)
	return nil
}
func (p *process) ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		select {
		case <-p.done:
			return errors.New("内核提前退出，请检查配置与端口")
		case <-ctx.Done():
			return fmt.Errorf("等待内核就绪 · %w", ctx.Err())
		case <-ticker.C:
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, p.Endpoint+"/configs", nil)
			req.Header.Set("Authorization", "Bearer "+p.Secret)
			resp, err := client.Do(req)
			if err != nil {
				continue
			}
			if p.tunnel != nil {
				var status struct{ Tun struct{ Enable bool } }
				decodeErr := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&status)
				resp.Body.Close()
				if decodeErr != nil || !status.Tun.Enable {
					return errors.New("内核未能启用 TUN")
				}
			} else {
				resp.Body.Close()
			}
			if resp.StatusCode != 200 {
				continue
			}
			if !p.Preview {
				conn, e := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p.Port), time.Second)
				if e != nil {
					continue
				}
				conn.Close()
			}
			return nil
		}
	}
}
func (r *Coordinator) observe(p *process, done, helperDone <-chan struct{}) {
	helperExited := false
	select {
	case <-done:
	case <-helperDone:
		helperExited = true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == p && p.done == done {
		p.Phase = Failed
		if helperExited {
			p.terminate()
			r.log.record("异常", "TUN 服务意外退出，内核已停止")
		} else {
			r.log.record("异常", "内核意外退出")
		}
		_ = p.closeTunnel()
		if !p.Preview && p.Mode == platform.System {
			_ = r.Proxy.Restore(context.Background())
		}
	}
}
func (p *process) closeTunnel() error {
	if p.tunnel == nil {
		return nil
	}
	err := p.tunnel.Close()
	p.tunnel = nil
	return err
}
func (p *process) terminate() {
	_ = p.cmd.Process.Signal(os.Interrupt)
	select {
	case <-p.done:
	case <-time.After(2 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.done
	}
}
func (r *Coordinator) stop() error {
	p := r.current
	if p == nil {
		return nil
	}
	r.current = nil
	r.log.record("内核", "停止运行")
	r.generation++
	p.terminate()
	if p.tunnel != nil {
		return p.closeTunnel()
	}
	if !p.Preview && p.Mode == platform.System {
		return r.Proxy.Restore(context.Background())
	}
	return nil
}
func (r *Coordinator) Stop() error { r.mu.Lock(); defer r.mu.Unlock(); return r.stop() }
func (r *Coordinator) state() State {
	if r.current == nil {
		return State{Phase: Idle, Generation: r.generation}
	}
	return r.current.State
}
func (r *Coordinator) Snapshot() State { r.mu.Lock(); defer r.mu.Unlock(); return r.state() }
