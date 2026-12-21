// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

// Client speaks the authenticated local IPC protocol of the kernel service.
type Client struct {
	UserRoot string
}

func NewClient(userRoot string) *Client { return &Client{UserRoot: userRoot} }

func (c *Client) call(ctx context.Context, req request) (response, error) {
	var resp response
	token, err := readToken(c.UserRoot)
	if err != nil {
		return resp, err
	}
	req.Token = token
	conn, err := dialIPC(ctx)
	if err != nil {
		return resp, err
	}
	defer conn.Close()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-done:
		}
	}()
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

// Ping verifies that the service is reachable and authenticates the token.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.call(ctx, request{Command: cmdPing})
	return err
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
	resp, err := c.call(ctx, request{Command: cmdLaunch, Spec: &spec})
	if err != nil {
		return nil, err
	}
	if resp.State == nil {
		return nil, errors.New("内核服务未返回运行状态")
	}
	p := &remoteProcess{
		client: c,
		state:  *resp.State,
		alive:  true,
		onExit: onExit,
		stop:   make(chan struct{}),
	}
	if onExit != nil {
		go p.monitor()
	}
	return p, nil
}

type remoteProcess struct {
	client *Client
	onExit func(ports.Process)

	mu    sync.Mutex
	state model.State
	alive bool

	stop chan struct{}
	once sync.Once
}

func (p *remoteProcess) Alive() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.alive
}

func (p *remoteProcess) Reload(ctx context.Context, raw []byte) error {
	resp, err := p.client.call(ctx, request{Command: cmdReload, Config: raw})
	if err != nil {
		if errors.Is(err, ErrUnavailable) {
			p.finish(true)
		}
		return err
	}
	if resp.State != nil {
		p.mu.Lock()
		p.state = *resp.State
		p.mu.Unlock()
	}
	return nil
}

func (p *remoteProcess) Stop() error {
	p.finish(false)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err := p.client.call(ctx, request{Command: cmdStop})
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
			if errors.Is(err, ErrUnavailable) {
				failures++
				if failures >= 2 {
					p.finish(true)
					return
				}
			}
			continue
		}
		failures = 0
		p.mu.Lock()
		p.state = state
		p.mu.Unlock()
		if state.Phase != model.RunningPhase {
			p.finish(true)
			return
		}
	}
}

// Supervisor routes privileged TUN launches through the kernel service and
// falls back to the local process supervisor for unprivileged modes.
type Supervisor struct {
	Local  ports.Supervisor
	Client *Client
}

func NewSupervisor(local ports.Supervisor, client *Client) *Supervisor {
	return &Supervisor{Local: local, Client: client}
}

func (s *Supervisor) Launch(ctx context.Context, spec model.CoreSpec, onExit func(ports.Process)) (ports.Process, error) {
	if spec.State.Mode == model.Tun && s.Client != nil {
		proc, err := s.Client.Launch(ctx, spec, onExit)
		if err == nil {
			return proc, nil
		}
		if !errors.Is(err, ErrUnavailable) {
			return nil, fmt.Errorf("内核服务启动失败 · %w", err)
		}
	}
	if s.Local == nil {
		return nil, errors.New("内核进程管理器不可用")
	}
	return s.Local.Launch(ctx, spec, onExit)
}

var (
	_ ports.Supervisor = (*Supervisor)(nil)
	_ ports.Process    = (*remoteProcess)(nil)
)
