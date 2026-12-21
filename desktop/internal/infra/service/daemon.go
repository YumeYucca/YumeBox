// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/internal/infra/process"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

// daemon owns the single privileged kernel instance and answers IPC requests.
type daemon struct {
	token   string
	manager *process.Manager

	op sync.Mutex // serializes launch, reload and stop

	mu    sync.Mutex
	proc  ports.Process
	spec  model.CoreSpec
	state model.State
}

func newDaemon() (*daemon, error) {
	cfg, err := loadInstallConfig()
	if err != nil {
		return nil, fmt.Errorf("读取内核服务配置失败 · %w", err)
	}
	root := serviceRoot()
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	return &daemon{
		token:   cfg.Token,
		manager: process.New(root),
		state:   model.State{Phase: model.IdlePhase},
	}, nil
}

func (d *daemon) snapshot() model.State {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state
}

func (d *daemon) observe(proc ports.Process) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.proc != proc {
		return
	}
	d.proc = nil
	d.state.Phase = model.FailedPhase
}

func (d *daemon) respond(req request) response {
	if !authorize(d.token, req.Token) {
		return response{Error: "内核服务鉴权失败"}
	}
	switch req.Command {
	case cmdPing:
		state := d.snapshot()
		return response{
			OK:     true,
			Status: &model.ServiceStatus{Supported: true, Installed: true, Running: true},
			State:  &state,
		}
	case cmdStatus:
		state := d.snapshot()
		return response{
			OK:     true,
			Status: &model.ServiceStatus{Supported: true, Installed: true, Running: true},
			State:  &state,
		}
	case cmdLaunch:
		state, err := d.launch(req.Spec)
		if err != nil {
			return response{Error: err.Error()}
		}
		return response{OK: true, State: &state}
	case cmdReload:
		state, err := d.reload(req.Config)
		if err != nil {
			return response{Error: err.Error()}
		}
		return response{OK: true, State: &state}
	case cmdStop:
		state, err := d.stop()
		if err != nil {
			return response{Error: err.Error()}
		}
		return response{OK: true, State: &state}
	default:
		return response{Error: "未知的内核服务指令"}
	}
}

func validSpec(spec *model.CoreSpec) error {
	if spec == nil {
		return errors.New("缺少内核启动参数")
	}
	if len(spec.Config) == 0 || len(spec.Config) > 32<<20 {
		return errors.New("内核配置无效")
	}
	if !filepath.IsAbs(spec.Executable) || !filepath.IsAbs(spec.Home) {
		return errors.New("内核路径无效")
	}
	name := strings.ToLower(filepath.Base(spec.Executable))
	if !strings.HasPrefix(name, "mihomo-alpha") && !strings.HasPrefix(name, "mihomo-meta") {
		return errors.New("内核服务只允许启动 Mihomo 内核")
	}
	switch spec.State.Mode {
	case model.System, model.CoreOnly, model.Tun:
	default:
		return errors.New("内核服务收到无效的网络模式")
	}
	return nil
}

func (d *daemon) launch(spec *model.CoreSpec) (model.State, error) {
	if err := validSpec(spec); err != nil {
		return d.snapshot(), err
	}
	d.op.Lock()
	defer d.op.Unlock()
	_, _ = d.stopLocked()
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	proc, err := d.manager.Launch(ctx, *spec, d.observe)
	if err != nil {
		d.mu.Lock()
		d.state = model.State{Phase: model.FailedPhase, Kernel: spec.Kernel, ProfileID: spec.State.ProfileID, Mode: spec.State.Mode, Port: spec.State.Port, Endpoint: spec.State.Endpoint}
		d.mu.Unlock()
		return d.snapshot(), err
	}
	state := spec.State
	state.Phase = model.RunningPhase
	state.Started = time.Now()
	d.mu.Lock()
	d.proc = proc
	d.spec = *spec
	d.state = state
	d.mu.Unlock()
	return state, nil
}

func (d *daemon) reload(config []byte) (model.State, error) {
	if len(config) == 0 || len(config) > 32<<20 {
		return d.snapshot(), errors.New("内核配置无效")
	}
	d.op.Lock()
	defer d.op.Unlock()
	d.mu.Lock()
	proc := d.proc
	spec := d.spec
	d.mu.Unlock()
	if proc == nil {
		return d.snapshot(), errors.New("内核服务中当前没有运行中的内核")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := proc.Reload(ctx, config); err != nil {
		return d.snapshot(), err
	}
	d.mu.Lock()
	if d.proc == proc {
		d.spec = spec
		d.spec.Config = config
		d.state.Generation++
	}
	state := d.state
	d.mu.Unlock()
	return state, nil
}

func (d *daemon) stop() (model.State, error) {
	d.op.Lock()
	defer d.op.Unlock()
	d.mu.Lock()
	proc := d.proc
	d.proc = nil
	d.spec = model.CoreSpec{}
	d.state = model.State{Phase: model.IdlePhase, Generation: d.state.Generation}
	d.mu.Unlock()
	if proc == nil {
		return d.snapshot(), nil
	}
	return d.snapshot(), proc.Stop()
}

func (d *daemon) stopLocked() (model.State, error) {
	d.mu.Lock()
	proc := d.proc
	d.proc = nil
	d.state = model.State{Phase: model.IdlePhase, Generation: d.state.Generation}
	d.mu.Unlock()
	if proc == nil {
		return d.snapshot(), nil
	}
	return d.snapshot(), proc.Stop()
}

// shutdown releases the kernel when the service process stops.
func (d *daemon) shutdown() {
	d.op.Lock()
	defer d.op.Unlock()
	_, _ = d.stopLocked()
}

func serveConn(d *daemon, conn interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
}) {
	for {
		var req request
		if err := readMessage(conn, &req); err != nil {
			return
		}
		resp := d.respond(req)
		if err := writeMessage(conn, resp); err != nil {
			return
		}
	}
}
