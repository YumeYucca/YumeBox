// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package process

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

// Manager launches official Mihomo processes and owns their live handles.
type Manager struct {
	Root         string
	IPCUser      *uint32
	IPCOwnerFile string
}

// A data directory owns one kernel. PID reuse must never turn a stale record
// into permission to stop another copy of Mihomo.
type childRecord struct {
	Owner   int
	PID     int
	Started int64
	Kernel  string
}

func New(root string) *Manager { return &Manager{Root: root} }

func (m *Manager) Cleanup(assets string) {
	data, err := os.ReadFile(m.recordPath())
	if err != nil {
		return
	}
	var child childRecord
	// An upgrade may still need to reap a child left by the old Meta build.
	if json.Unmarshal(data, &child) != nil || child.PID <= 0 || child.Started <= 0 || child.Owner <= 0 ||
		(!model.ValidKernel(child.Kernel) && child.Kernel != "meta") {
		return
	}
	if ownerStart := processStart(child.Owner); ownerStart != 0 && ownerStart <= child.Started {
		return
	}
	terminateStale(filepath.Join(assets, kernel.BinaryName(child.Kernel)), child)
}

func (m *Manager) recordPath() string {
	return filepath.Join(m.Root, "logs", "managed-core.json")
}

// Crash recovery is a fallback for the OS parent-death signal or job object.
// If the OS cannot identify this child, never guess from its name.
func (m *Manager) track(pid int, branch string) func() {
	started := processStart(pid)
	if started == 0 {
		return func() {}
	}
	path := m.recordPath()
	tmp, err := os.CreateTemp(filepath.Dir(path), ".managed-core-*")
	if err != nil {
		return func() {}
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(childRecord{Owner: os.Getpid(), PID: pid, Started: started, Kernel: branch})
	if closeErr := tmp.Close(); err != nil || closeErr != nil {
		return func() {}
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return func() {}
	}
	return func() { _ = os.Remove(path) }
}

// waitPort waits for a killed stale kernel to release the port.
func waitPort(ctx context.Context, address string, deadline time.Time) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		listener, err := net.Listen("tcp", address)
		if err == nil {
			return listener.Close()
		}
		if time.Now().After(deadline) {
			return err
		}
		timer := time.NewTimer(50 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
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
	if runes := []rune(text); len(runes) > 300 {
		text = string(runes[len(runes)-300:])
	}
	return " · " + text
}

func (m *Manager) Launch(ctx context.Context, spec model.CoreSpec, onExit func(ports.Process)) (ports.Process, error) {
	deadline := time.Now().Add(2 * time.Second)
	for _, port := range spec.State.ProxyListenerPorts() {
		if err := waitPort(ctx, spec.State.ProxyAddress(port), deadline); err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("端口 %d 已被占用", port)
		}
	}
	client, err := controller.NewIPC(spec.State.Endpoint)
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
	cleanup, err := kernel.PrepareEndpoint(spec.State.Endpoint, m.IPCUser)
	if err != nil {
		_ = logFile.Close()
		return nil, err
	}
	if err := configureIPC(cmd, spec.State.Endpoint, m.IPCOwnerFile); err != nil {
		cleanup()
		_ = logFile.Close()
		return nil, err
	}
	cmd.Stdout, cmd.Stderr = logFile, logFile
	attach(cmd)
	if err := cmd.Start(); err != nil {
		cleanup()
		_ = logFile.Close()
		return nil, fmt.Errorf("启动内核失败 · %w", err)
	}
	releaseProcess := attachAfterStart(cmd)
	done := make(chan struct{})
	p := &live{spec: spec, alive: true, cmd: cmd, done: done, config: spec.Config, client: client, log: logPath}
	untrack := m.track(cmd.Process.Pid, spec.Kernel)
	go func() {
		_ = cmd.Wait()
		cleanup()
		untrack()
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
	waitingForTun := false
	for {
		select {
		case <-p.done:
			return errors.New("内核提前退出")
		case <-ctx.Done():
			if waitingForTun && errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return fmt.Errorf("内核未能启用 TUN · %w", ctx.Err())
			}
			return fmt.Errorf("等待内核就绪 · %w", ctx.Err())
		case <-ticker.C:
			attempt, attemptCancel := context.WithTimeout(ctx, time.Second)
			var status struct {
				MixedPort int `json:"mixed-port"`
				HTTPPort  int `json:"port"`
				SOCKSPort int `json:"socks-port"`
				Tun       struct{ Enable bool }
			}
			err := p.client.Configs(attempt, &status)
			attemptCancel()
			if err != nil {
				continue
			}
			if status.MixedPort != p.spec.State.Port || status.HTTPPort != p.spec.State.HTTPPort ||
				status.SOCKSPort != p.spec.State.SOCKSPort {
				continue
			}
			// Mihomo opens the mixed listener before creating the TUN adapter.
			waitingForTun = model.UsesTun(p.spec.State.Mode) && !status.Tun.Enable
			if waitingForTun {
				continue
			}
			if proxyListenersReady(ctx, p.spec.State) {
				return nil
			}
		}
	}
}

func proxyListenersReady(ctx context.Context, state model.State) bool {
	dial := net.Dialer{Timeout: time.Second}
	for _, port := range state.ProxyListenerPorts() {
		conn, err := dial.DialContext(ctx, "tcp", state.ProxyAddress(port))
		if err != nil {
			return false
		}
		conn.Close()
	}
	return true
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
