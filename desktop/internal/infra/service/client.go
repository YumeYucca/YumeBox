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

package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

// Client speaks the authenticated local IPC protocol of the kernel service.
type Client struct {
	UserRoot string
}

func NewClient(userRoot string) *Client { return &Client{UserRoot: userRoot} }

func (c *Client) call(ctx context.Context, req request) (response, error) {
	conn, err := dialAuthenticated(ctx, c.UserRoot, &req)
	if err != nil {
		return response{}, err
	}
	defer conn.Close()
	return exchange(ctx, conn, req)
}

func dialAuthenticated(ctx context.Context, root string, req *request) (io.ReadWriteCloser, error) {
	token, err := readToken(root)
	if err != nil {
		return nil, err
	}
	req.Token = token
	return dialIPC(ctx)
}

func exchange(ctx context.Context, conn io.ReadWriteCloser, req request) (response, error) {
	var resp response
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if err := writeMessage(conn, req); err != nil {
		if ctx.Err() != nil {
			return resp, ctx.Err()
		}
		return resp, errors.Join(ErrUnavailable, err)
	}
	if err := readMessage(conn, &resp); err != nil {
		if ctx.Err() != nil {
			return resp, ctx.Err()
		}
		return resp, errors.Join(ErrUnavailable, err)
	}
	if !resp.OK {
		message := resp.Error
		if message == "" {
			message = "内核服务请求失败"
		}
		return resp, errors.New(message)
	}
	return resp, nil
}

var errOutdated = errors.New("内核服务需要更新")

// Ping verifies that the service is reachable and authenticates the token.
func (c *Client) Ping(ctx context.Context) error {
	resp, err := c.call(ctx, request{Command: cmdPing})
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, resolveErr := filepath.EvalSymlinks(exe); resolveErr == nil {
		exe = resolved
	}
	stamp, err := bundleStamp(exe, c.UserRoot)
	if err != nil {
		return err
	}
	if resp.Protocol != protocolVersion || resp.Bundle != stamp {
		return errOutdated
	}
	return nil
}

// Status queries the service and returns the kernel state it currently owns.
func (c *Client) Status(ctx context.Context) (model.State, error) {
	resp, err := c.call(ctx, request{Command: cmdStatus})
	if err != nil {
		return model.State{}, err
	}
	if resp.State == nil {
		return model.State{Phase: model.IdlePhase}, nil
	}
	return *resp.State, nil
}

// StopKernel stops any kernel currently owned by the service.
func (c *Client) StopKernel(ctx context.Context) error {
	_, err := c.call(ctx, request{Command: cmdStop})
	return err
}

// Launch starts a kernel inside the privileged service.
func (c *Client) Launch(ctx context.Context, spec model.CoreSpec, onExit func(ports.Process)) (ports.Process, error) {
	// Keep the launch channel open for the lifetime of this kernel. A GUI
	// crash or cancelled launch releases only the instance it started.
	spec.Home, spec.Executable = "", ""
	req := request{Command: cmdLaunch, Spec: &spec}
	conn, err := dialAuthenticated(ctx, c.UserRoot, &req)
	if err != nil {
		return nil, err
	}
	resp, err := exchange(ctx, conn, req)
	if err == nil {
		err = ctx.Err()
	}
	if err == nil && (resp.State == nil || resp.State.Phase != model.RunningPhase || resp.State.Started.IsZero()) {
		err = errors.New("内核服务未返回运行状态")
	}
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	p := &remoteProcess{
		client:  c,
		lease:   conn,
		started: resp.State.Started,
		alive:   true,
		onExit:  onExit,
		stop:    make(chan struct{}),
	}
	if onExit != nil {
		go p.monitor()
	}
	return p, nil
}

type remoteProcess struct {
	client *Client
	onExit func(ports.Process)

	mu      sync.Mutex
	started time.Time
	lease   io.Closer
	alive   bool

	stop chan struct{}
	once sync.Once
}

func (p *remoteProcess) Managed() {}

func (p *remoteProcess) Alive() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.alive
}

func (p *remoteProcess) ProxyPorts(ctx context.Context, state model.State) (model.ProxyPorts, error) {
	client, err := controller.NewIPC(state.Endpoint)
	if err != nil {
		return model.ProxyPorts{}, err
	}
	return client.ProxyPorts(ctx, state)
}

func (p *remoteProcess) Reload(ctx context.Context, raw []byte) error {
	resp, err := p.client.call(ctx, request{Command: cmdReload, Config: raw, Started: p.started})
	if err != nil {
		if errors.Is(err, ErrUnavailable) || (resp.State != nil && (resp.State.Phase != model.RunningPhase || !resp.State.Started.Equal(p.started))) {
			p.finish(true)
		}
		return err
	}
	return nil
}

func (p *remoteProcess) Stop() error {
	p.finish(false)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err := p.client.call(ctx, request{Command: cmdStop, Started: p.started})
	if errors.Is(err, ErrUnavailable) {
		return nil
	}
	return err
}

func (p *remoteProcess) finish(notify bool) {
	p.once.Do(func() {
		p.mu.Lock()
		wasAlive := p.alive
		p.alive = false
		p.mu.Unlock()
		close(p.stop)
		_ = p.lease.Close()
		if notify && wasAlive && p.onExit != nil {
			go p.onExit(p)
		}
	})
}

func (p *remoteProcess) monitor() {
	ticker := time.NewTicker(900 * time.Millisecond)
	defer ticker.Stop()
	failures := 0
	for {
		select {
		case <-p.stop:
			return
		case <-ticker.C:
		}
		ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
		state, err := p.client.Status(ctx)
		cancel()
		if err != nil {
			failures++
			if failures < 3 {
				continue
			}
		}
		if err != nil || state.Phase != model.RunningPhase || !state.Started.Equal(p.started) {
			p.finish(true)
			return
		}
		failures = 0
	}
}

// The desktop stays unprivileged. Only TUN requires the installed service, but
// on macOS an installed service runs every kernel: the desktop user cannot take
// over the ports of a root kernel right after it exits.
type Supervisor struct {
	Local   ports.Supervisor
	manager *Manager
}

func NewSupervisor(local ports.Supervisor, manager *Manager) *Supervisor {
	return &Supervisor{Local: local, manager: manager}
}

func (s *Supervisor) Prepare(ctx context.Context, spec model.CoreSpec) error {
	if !model.UsesTun(spec.State.Mode) {
		return nil
	}
	return s.manager.ensureReady(ctx)
}

func (s *Supervisor) Launch(ctx context.Context, spec model.CoreSpec, onExit func(ports.Process)) (ports.Process, error) {
	tun := model.UsesTun(spec.State.Mode)
	if tun || runtime.GOOS == "darwin" && s.manager.Status().Ready() {
		if !tun {
			spec.State.Mode = model.CoreOnly
		}
		proc, err := NewClient(s.manager.UserRoot).Launch(ctx, spec, onExit)
		if err != nil {
			return nil, fmt.Errorf("内核服务启动失败 · %w", err)
		}
		return proc, nil
	}
	if s.Local == nil {
		return nil, errors.New("内核进程管理器不可用")
	}
	if err := s.waitPorts(ctx, spec.State); err != nil {
		return nil, err
	}
	return s.Local.Launch(ctx, spec, onExit)
}

// waitPorts covers a root kernel followed by a local one, such as after the
// service is uninstalled.
func (s *Supervisor) waitPorts(ctx context.Context, state model.State) error {
	if state.Port == 0 || state.MixedHost != "" && state.MixedHost != "127.0.0.1" {
		return nil
	}
	lingers := func() bool { return model.PortLingers(state.Port) }
	if !lingers() {
		return nil
	}
	s.manager.progress(ctx, "正在等待 macOS 释放端口，最多约 1 分钟")
	// Clients that keep a dead connection open hold the port for a minute.
	for deadline := time.Now().Add(70 * time.Second); lingers() && time.Now().Before(deadline); {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return nil
}

var (
	_ ports.KernelSupervisor = (*Supervisor)(nil)
	_ ports.ManagedProcess   = (*remoteProcess)(nil)
)
