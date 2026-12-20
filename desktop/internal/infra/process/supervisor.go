// SPDX-License-Identifier: AGPL-3.0-only

package process

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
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
}

func New(root string) *Manager {
	return &Manager{Root: root}
}

type live struct {
	spec   model.CoreSpec
	mu     sync.Mutex
	alive  bool
	cmd    *exec.Cmd
	done   chan struct{}
	config []byte
	client *controller.Client
}

func (m *Manager) Launch(ctx context.Context, spec model.CoreSpec, onExit func(ports.Process)) (ports.Process, error) {
	if !spec.State.Preview {
		if _, err := model.AvailablePort(spec.State.Port); err != nil {
			return nil, fmt.Errorf("端口 %d 已被占用", spec.State.Port)
		}
	}
	client, err := controller.Open(spec.State.Endpoint, spec.State.Secret)
	if err != nil {
		return nil, err
	}
	logDir := filepath.Join(m.Root, "logs")
	if err = os.MkdirAll(logDir, 0o700); err != nil {
		return nil, err
	}
	logFile, err := os.OpenFile(filepath.Join(logDir, "core.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	_, _ = fmt.Fprintf(logFile, "=== %s kernel=%s mode=%s preview=%t home=%s ===\n", time.Now().Format(time.RFC3339), spec.Kernel, spec.State.Mode, spec.State.Preview, spec.Home)
	cmd := kernel.Command(context.Background(), spec.Executable, spec.Home, spec.Config, false)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	p := &live{spec: spec, alive: true, config: spec.Config, client: client}
	attach(cmd)
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return nil, err
	}
	done := make(chan struct{})
	p.cmd = cmd
	p.done = done
	go func() {
		_ = cmd.Wait()
		_ = logFile.Close()
		close(done)
	}()
	if err := p.ready(ctx); err != nil {
		p.terminate()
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
			return errors.New("内核提前退出，请检查配置与端口")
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
			if !p.spec.State.Preview && p.spec.State.Mode == model.Tun && !status.Tun.Enable {
				return errors.New("内核未能启用 TUN")
			}
			if !p.spec.State.Preview {
				conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p.spec.State.Port), time.Second)
				if dialErr != nil {
					continue
				}
				conn.Close()
			}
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
