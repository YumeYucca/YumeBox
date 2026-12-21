// SPDX-License-Identifier: AGPL-3.0-only

package process

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

// Manager launches official Mihomo processes and owns their live handles.
type Manager struct {
	Root string

	mu   sync.Mutex
	pids map[uint32]bool
}

func New(root string) *Manager {
	return &Manager{Root: root, pids: map[uint32]bool{}}
}

// Cleanup terminates kernels left behind by a previous run (crash, forced
// kill, old binary). Only bundled Mihomo binaries in the assets directory
// are considered, so unrelated proxy clients are never touched.
func Cleanup(assets string) {
	executables := []string{
		filepath.Join(assets, kernel.BinaryName(model.KernelAlpha)),
		filepath.Join(assets, kernel.BinaryName(model.KernelMeta)),
	}
	for _, exe := range executables {
		terminateStale(exe, nil)
	}
}

func (m *Manager) track(pid int, live bool) {
	if pid <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if live {
		m.pids[uint32(pid)] = true
	} else {
		delete(m.pids, uint32(pid))
	}
}

func (m *Manager) livePIDs() map[uint32]bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[uint32]bool, len(m.pids))
	for pid := range m.pids {
		out[pid] = true
	}
	return out
}

// waitPort waits for a killed stale kernel to release the port.
func waitPort(port int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		_, err := model.AvailablePort(port)
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

type live struct {
	spec   model.CoreSpec
	mu     sync.Mutex
	alive  bool
	cmd    *exec.Cmd
	done   chan struct{}
	config []byte
	client *controller.Client
	log    string
}

func tail(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "===") {
			continue
		}
		lines = append(lines, line)
		if len(lines) > 6 {
			lines = lines[len(lines)-6:]
		}
	}
	if len(lines) == 0 {
		return ""
	}
	text := strings.Join(lines, " | ")
	if len(text) > 300 {
		text = text[len(text)-300:]
	}
	return " · " + text
}

func (m *Manager) Launch(ctx context.Context, spec model.CoreSpec, onExit func(ports.Process)) (ports.Process, error) {
	terminateStale(spec.Executable, m.livePIDs())
	if err := waitPort(spec.State.Port, 2*time.Second); err != nil {
		return nil, fmt.Errorf("端口 %d 已被占用", spec.State.Port)
	}
	client, err := controller.Open(spec.State.Endpoint, spec.State.Secret)
	if err != nil {
		return nil, err
	}
	logDir := filepath.Join(m.Root, "logs")
	if err = os.MkdirAll(logDir, 0o700); err != nil {
		return nil, err
	}
	logPath := filepath.Join(logDir, "core.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	_, _ = fmt.Fprintf(logFile, "=== %s kernel=%s mode=%s home=%s ===\n", time.Now().Format(time.RFC3339), spec.Kernel, spec.State.Mode, spec.Home)
	cmd := kernel.Command(context.Background(), spec.Executable, spec.Home, spec.Config, false)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	attach(cmd)
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return nil, fmt.Errorf("启动内核失败 · %w", err)
	}
	releaseProcess := attachAfterStart(cmd)
	done := make(chan struct{})
	p := &live{spec: spec, alive: true, cmd: cmd, done: done, config: spec.Config, client: client, log: logPath}
	m.track(cmd.Process.Pid, true)
	go func() {
		_ = cmd.Wait()
		m.track(cmd.Process.Pid, false)
		releaseProcess()
		_ = logFile.Close()
		close(done)
	}()
	if err := p.ready(ctx); err != nil {
		p.terminate()
		if detail := tail(logPath); detail != "" {
			return nil, fmt.Errorf("%w%s", err, detail)
		}
		return nil, err
	}
	go p.observe(func(proc ports.Process) {
		if onExit != nil {
			onExit(proc)
		}
	})
	return p, nil
}

func (p *live) observe(report func(ports.Process)) {
	<-p.done
	p.mu.Lock()
	p.alive = false
	p.mu.Unlock()
	report(p)
}

func (p *live) Alive() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.alive
}

func (p *live) ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-p.done:
			return errors.New("内核提前退出")
		case <-ctx.Done():
			return fmt.Errorf("等待内核就绪 · %w", ctx.Err())
		case <-ticker.C:
			attempt, attemptCancel := context.WithTimeout(ctx, time.Second)
			var status struct{ Tun struct{ Enable bool } }
			err := p.client.Configs(attempt, &status)
			attemptCancel()
			if err != nil {
				continue
			}
			if p.spec.State.Mode == model.Tun && !status.Tun.Enable {
				return errors.New("内核未能启用 TUN")
			}
			conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p.spec.State.Port), time.Second)
			if dialErr != nil {
				continue
			}
			conn.Close()
			return nil
		}
	}
}

func (p *live) apply(ctx context.Context, raw []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err := p.client.UpdateConfig(ctx, raw)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("热重载失败 · %w", ctx.Err())
		}
		return fmt.Errorf("热重载失败 · %w", err)
	}
	return p.ready(ctx)
}

// Reload only inside a single core home. Credentials and listeners belong to
// the live process, so an in-place reload must keep them stable.
func (p *live) Reload(ctx context.Context, raw []byte) error {
	if err := p.apply(ctx, raw); err != nil {
		restore, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if undo := p.apply(restore, p.config); undo != nil {
			return errors.Join(err, fmt.Errorf("回滚失败 · %w", undo), p.Stop())
		}
		return err
	}
	p.config = raw
	return nil
}

func (p *live) terminate() {
	p.mu.Lock()
	if !p.alive {
		p.mu.Unlock()
		return
	}
	p.alive = false
	cmd, done := p.cmd, p.done
	p.mu.Unlock()
	if cmd == nil || cmd.Process == nil || done == nil {
		return
	}
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		_ = cmd.Process.Kill()
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
}

func (p *live) Stop() error {
	p.terminate()
	return nil
}

var (
	_ ports.Supervisor = (*Manager)(nil)
	_ ports.Process    = (*live)(nil)
)
