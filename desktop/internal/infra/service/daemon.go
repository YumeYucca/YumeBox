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
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/config"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/process"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

// daemon owns the single privileged kernel instance and answers IPC requests.
type daemon struct {
	bundle        string
	token         string
	userRoot      string
	allowedUID    uint32
	hasAllowedUID bool
	closed        bool
	manager       *process.Manager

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
	manager := process.New(root)
	manager.IPCOwnerFile = TokenPath(cfg.UserRoot)
	manager.Cleanup(root)
	if err := config.MigrateProfiles(root, "work", "profiles"); err != nil {
		return nil, fmt.Errorf("迁移服务工作目录失败: %w", err)
	}
	var allowedUID uint32
	var hasAllowedUID bool
	if cfg.UserUID != nil {
		allowedUID, hasAllowedUID = *cfg.UserUID, true
	} else {
		allowedUID, hasAllowedUID = userRootUID(cfg.UserRoot)
	}
	return &daemon{
		bundle:        cfg.Bundle,
		token:         cfg.Token,
		userRoot:      cfg.UserRoot,
		allowedUID:    allowedUID,
		hasAllowedUID: hasAllowedUID,
		manager:       manager,
		state:         model.State{Phase: model.IdlePhase},
	}, nil
}

func (d *daemon) allowPeer(conn io.ReadWriteCloser) bool {
	d.mu.Lock()
	uid, has := d.allowedUID, d.hasAllowedUID
	if !has {
		if resolved, ok := userRootUID(d.userRoot); ok {
			d.allowedUID, d.hasAllowedUID = resolved, true
			uid, has = resolved, true
		}
	}
	d.mu.Unlock()
	return authorizePeer(conn, uid, has)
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
	d.spec = model.CoreSpec{}
	d.state.Phase = model.FailedPhase
}

func (d *daemon) respond(req request) response {
	if !authorize(d.token, req.Token) {
		return response{Error: "内核服务鉴权失败"}
	}
	var state model.State
	var err error
	switch req.Command {
	case cmdPing:
		return response{OK: true, Protocol: protocolVersion, Bundle: d.bundle}
	case cmdStatus:
		state = d.snapshot()
	case cmdLaunch:
		state, err = d.launch(req.Spec)
	case cmdReload:
		state, err = d.reload(req.Started, req.Config)
	case cmdStop:
		state, err = d.stop(req.Started)
	default:
		return response{Error: "未知的内核服务指令"}
	}
	if err != nil {
		return response{Error: err.Error(), State: &state}
	}
	return response{OK: true, State: &state}
}

func (d *daemon) launch(spec *model.CoreSpec) (model.State, error) {
	d.op.Lock()
	defer d.op.Unlock()
	if d.closed || spec == nil {
		return d.snapshot(), errors.New("内核服务无法接受启动请求")
	}
	if err := d.prepare(spec); err != nil {
		return d.snapshot(), err
	}
	if _, err := d.stopLocked(); err != nil {
		return d.snapshot(), err
	}
	d.mu.Lock()
	if d.hasAllowedUID {
		uid := d.allowedUID
		d.manager.IPCUser = &uid
	}
	d.mu.Unlock()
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
	if !proc.Alive() {
		d.mu.Unlock()
		return d.snapshot(), errors.New("内核提前退出")
	}
	d.proc = proc
	d.spec = *spec
	d.spec.State = state
	d.state = state
	d.mu.Unlock()
	return state, nil
}

func (d *daemon) reload(started time.Time, config []byte) (model.State, error) {
	d.op.Lock()
	defer d.op.Unlock()
	d.mu.Lock()
	proc := d.proc
	spec := d.spec
	d.mu.Unlock()
	if proc == nil || !spec.State.Started.Equal(started) {
		return d.snapshot(), errors.New("内核服务中当前没有运行中的内核")
	}
	spec.Config = config
	if err := d.prepare(&spec); err != nil {
		return d.snapshot(), err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := proc.Reload(ctx, spec.Config); err != nil {
		if !proc.Alive() {
			d.observe(proc)
		}
		return d.snapshot(), err
	}
	d.mu.Lock()
	if d.proc == proc {
		d.spec = spec
		d.state.Generation++
	}
	state := d.state
	d.mu.Unlock()
	return state, nil
}

func (d *daemon) stop(started time.Time) (model.State, error) {
	d.op.Lock()
	defer d.op.Unlock()
	if state := d.snapshot(); !started.IsZero() && !started.Equal(state.Started) {
		return state, nil
	}
	return d.stopLocked()
}

func (d *daemon) stopLocked() (model.State, error) {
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

// shutdown releases the kernel when the service process stops.
func (d *daemon) shutdown() {
	d.op.Lock()
	defer d.op.Unlock()
	d.closed = true
	_, _ = d.stopLocked()
}

type deadlineConn interface {
	SetReadDeadline(time.Time) error
	SetWriteDeadline(time.Time) error
}

const (
	ipcReadTimeout  = 15 * time.Second
	ipcWriteTimeout = 15 * time.Second
	ipcAckTimeout   = 2 * time.Second
)

func serveConn(d *daemon, conn io.ReadWriteCloser) {
	if !d.allowPeer(conn) {
		return
	}
	dc, _ := conn.(deadlineConn)
	if dc != nil {
		_ = dc.SetReadDeadline(time.Now().Add(ipcReadTimeout))
	}
	var req request
	if err := readMessage(conn, &req); err != nil {
		return
	}
	resp := d.respond(req)
	if dc != nil {
		_ = dc.SetWriteDeadline(time.Now().Add(ipcWriteTimeout))
	}
	// Wait until the client has consumed the reply before closing the pipe.
	// The launch client holds this connection open until it releases the core.
	if err := writeMessage(conn, resp); err == nil {
		if dc != nil {
			if req.Command == cmdLaunch && resp.OK {
				_ = dc.SetReadDeadline(time.Time{})
			} else {
				_ = dc.SetReadDeadline(time.Now().Add(ipcAckTimeout))
			}
		}
		var end [1]byte
		_, _ = conn.Read(end[:])
	}
	if req.Command == cmdLaunch && resp.OK {
		started := resp.State.Started
		_, _ = d.stop(started)
	}
}
