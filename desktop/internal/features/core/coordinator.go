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

package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

type State = model.State
type Phase = model.Phase

const (
	Idle     Phase = model.IdlePhase
	Starting Phase = model.StartingPhase
	Running  Phase = model.RunningPhase
	Stopping Phase = model.StoppingPhase
	Failed   Phase = model.FailedPhase
)

type Event = model.Event
type Inspection = model.Inspection
type ProviderReport = model.ProviderReport

type instance struct {
	spec          model.CoreSpec
	state         model.State
	proc          ports.Process
	proxyApplied  bool
	preferredPort int
}

// Coordinator owns the kernel lifecycle state machine: compile, launch,
// hot reload, rollback, crash observation and proxy lease restoration.
type Coordinator struct {
	log        journal
	mu         sync.Mutex
	stateMu    sync.RWMutex
	published  State
	compiler   ports.ConfigCompiler
	supervisor ports.KernelSupervisor
	host       ports.HostNetwork
	catalog    ports.KernelCatalog
	root       string
	assets     string
	current    *instance
	generation uint64
}

func New(compiler ports.ConfigCompiler, supervisor ports.KernelSupervisor, host ports.HostNetwork, catalog ports.KernelCatalog, root, assets string) *Coordinator {
	return &Coordinator{
		log:       openJournal(root),
		published: State{Phase: Idle},
		compiler:  compiler, supervisor: supervisor, host: host, catalog: catalog,
		root: root, assets: assets,
	}
}

func (r *Coordinator) publishState() {
	st := r.state()
	r.stateMu.Lock()
	r.published = st
	r.stateMu.Unlock()
}

func (r *Coordinator) Verify(ctx context.Context, p model.Profile, key string, cfg model.Settings) (string, error) {
	spec, err := r.compiler.Compile(ctx, p, key, cfg, nil)
	if err != nil {
		return "", err
	}
	if p.Encrypted() {
		return "AGE · 校验通过，已隐藏解密内容", nil
	}
	var doc map[string]any
	if err = json.Unmarshal(spec.Config, &doc); err != nil {
		return "", err
	}
	return model.DisplayConfig(doc)
}

func (r *Coordinator) Start(ctx context.Context, p model.Profile, key string, cfg model.Settings) (State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	old := r.current
	preferred := cfg.Port
	if old != nil && old.state.Phase == Running && old.preferredPort == preferred {
		cfg.Port = old.state.Port
	} else if old == nil || old.state.Phase != Running || old.state.Port != preferred {
		if _, err := model.AvailablePort(preferred); err != nil && !model.PortLingers(preferred) {
			next, err := model.NextAvailablePort(preferred)
			if err != nil {
				return r.state(), err
			}
			cfg.Port = next
		}
	}
	spec, err := r.compiler.Compile(ctx, p, key, cfg, nil)
	if err != nil {
		r.log.record("异常", "运行配置编译或校验失败 · "+err.Error())
		return r.state(), err
	}
	if ctx.Err() != nil {
		return r.state(), ctx.Err()
	}
	if old != nil && old.state.Phase == Running && old.state.ProfileID == p.ID && old.state.Kernel == spec.Kernel &&
		old.state.Mode == cfg.Network && old.state.Port == cfg.Port && (!old.proxyApplied || old.spec.Proxy == cfg.Proxy) &&
		(!model.UsesTun(old.state.Mode) || old.spec.Tunnel == cfg.Tunnel) {
		err = r.reload(ctx, old, spec)
		if err != nil {
			r.log.record("异常", "热重载失败 · "+err.Error())
		} else {
			old.preferredPort = preferred
			r.log.record("配置", "热重载完成")
		}
		return r.state(), err
	}
	if err := r.supervisor.Prepare(ctx, spec); err != nil {
		r.log.record("异常", "内核服务准备失败 · "+err.Error())
		return r.state(), err
	}
	if ctx.Err() != nil {
		return r.state(), ctx.Err()
	}
	recoverOld := old != nil && old.state.Phase == Running
	keepProxy := recoverOld && old.proxyApplied && model.UsesSystemProxy(spec.State.Mode) && old.state.Port == cfg.Port && old.spec.Proxy == cfg.Proxy
	if old != nil {
		if err = r.stop(keepProxy); err != nil {
			r.log.record("异常", "停止旧内核失败 · "+err.Error())
			return r.state(), err
		}
	}
	if err = r.launch(ctx, spec, preferred, keepProxy); err != nil {
		r.log.record("异常", "启动内核或应用网络设置失败 · "+err.Error())
		if recoverOld && ctx.Err() == nil {
			restore, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if recovery := r.launch(restore, old.spec, old.preferredPort, keepProxy); recovery != nil {
				r.log.record("异常", "恢复旧内核失败 · "+recovery.Error())
				err = errors.Join(err, fmt.Errorf("恢复失败 · %w", recovery))
			}
		}
		if keepProxy && r.current == nil {
			err = errors.Join(err, r.releaseProxy(old))
		}
		return r.state(), err
	}
	if r.current != nil && r.current.state.Port != preferred {
		r.log.record("配置", fmt.Sprintf("端口 %d 已被占用，改用 %d", preferred, r.current.state.Port))
	}
	return r.state(), nil
}

func (r *Coordinator) launch(ctx context.Context, spec model.CoreSpec, preferred int, applied bool) error {
	// Only the desktop owns the host proxy. The privileged service and
	// process readiness check need the kernel's TUN mode alone.
	processSpec := spec
	if spec.State.Mode == model.SystemTun {
		processSpec.State.Mode = model.Tun
	}
	proc, err := r.supervisor.Launch(ctx, processSpec, func(p ports.Process) {
		r.observed(p)
	})
	if err != nil {
		return err
	}
	if !applied && model.UsesSystemProxy(spec.State.Mode) {
		if err := r.host.ApplyProxy(ctx, spec.State.Port, spec.Proxy); err != nil {
			return errors.Join(fmt.Errorf("应用系统代理失败 · %w", err), proc.Stop())
		}
		applied = true
	}
	r.generation++
	state := spec.State
	state.Generation = r.generation
	state.Started = time.Now()
	state.Phase = Running
	_, state.Managed = proc.(ports.ManagedProcess)
	r.current = &instance{spec: spec, state: state, proc: proc, proxyApplied: applied, preferredPort: preferred}
	r.publishState()
	r.log.record("内核", r.catalog.Label(r.root, r.assets, state.Kernel)+" 已启动 · "+state.Mode)
	return nil
}

func (r *Coordinator) observed(proc ports.Process) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil || r.current.proc != proc {
		return
	}
	r.current.state.Phase = Failed
	r.publishState()
	r.log.record("异常", "内核意外退出")
	r.releaseProxy(r.current)
}

// reload keeps credentials and listeners stable inside the live process.
func (r *Coordinator) reload(ctx context.Context, old *instance, next model.CoreSpec) error {
	raw, err := preserveController(next.Config, old.state.Endpoint, old.state.Secret)
	if err != nil {
		return err
	}
	if err := old.proc.Reload(ctx, raw); err != nil {
		if !old.proc.Alive() {
			r.abandon(old)
		}
		return err
	}
	r.generation++
	old.spec.Config = raw
	old.spec.Tunnel = next.Tunnel
	old.state.Generation = r.generation
	r.publishState()
	return nil
}

func preserveController(raw []byte, endpoint, secret string) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil || doc == nil {
		return nil, errors.New("内核配置无效")
	}
	doc["external-controller"] = endpoint
	doc["secret"] = secret
	return json.Marshal(doc)
}

// SetSystemProxy changes the host proxy without interrupting the live tunnel.
func (r *Coordinator) SetSystemProxy(ctx context.Context, enabled bool, options model.SystemProxySettings) (State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.current
	if p == nil || p.state.Phase != Running {
		return r.state(), errors.New("内核未运行")
	}
	if p.proxyApplied == enabled && (!enabled || p.spec.Proxy == options) {
		return p.state, nil
	}
	var err error
	if enabled {
		err = r.host.ApplyProxy(ctx, p.state.Port, options)
		if err != nil && p.proxyApplied {
			restore, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			rollback := r.host.ApplyProxy(restore, p.state.Port, p.spec.Proxy)
			if rollback == nil {
				return p.state, err
			}
			err = errors.Join(err, rollback, r.host.RestoreProxy(restore))
			p.proxyApplied = false
			p.state.Mode = model.NetworkMode(false, model.UsesTun(p.state.Mode))
			p.spec.State.Mode = p.state.Mode
			r.publishState()
		}
	} else {
		err = r.host.RestoreProxy(ctx)
	}
	if err != nil {
		return p.state, err
	}
	p.proxyApplied = enabled
	p.spec.Proxy = options
	p.state.Mode = model.NetworkMode(enabled, model.UsesTun(p.state.Mode))
	p.spec.State.Mode = p.state.Mode
	r.publishState()
	return p.state, nil
}

func (r *Coordinator) releaseProxy(p *instance) error {
	if !p.proxyApplied {
		return nil
	}
	if err := r.host.RestoreProxy(context.Background()); err != nil {
		r.log.record("异常", "系统代理恢复失败 · "+err.Error())
		return err
	}
	p.proxyApplied = false
	return nil
}

func (r *Coordinator) abandon(old *instance) {
	if r.current != old {
		return
	}
	r.current = nil
	r.log.record("内核", "停止运行")
	r.generation++
	r.publishState()
	r.releaseProxy(old)
}

func (r *Coordinator) stop(keepProxy bool) error {
	p := r.current
	if p == nil {
		return nil
	}
	r.current = nil
	r.log.record("内核", "停止运行")
	r.generation++
	r.publishState()
	err := p.proc.Stop()
	if err != nil || !keepProxy {
		return errors.Join(err, r.releaseProxy(p))
	}
	return nil
}

func (r *Coordinator) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stop(false)
}

func (r *Coordinator) state() State {
	if r.current == nil {
		return State{Phase: Idle, Generation: r.generation}
	}
	return r.current.state
}

func (r *Coordinator) Snapshot() State {
	r.stateMu.RLock()
	defer r.stateMu.RUnlock()
	return r.published
}

func (r *Coordinator) Inspect(ctx context.Context, p model.Profile, key string, cfg model.Settings) (Inspection, error) {
	return r.compiler.Inspect(ctx, p, key, cfg)
}

func (r *Coordinator) Prefetch(ctx context.Context, p model.Profile, progress func(int, int)) (ProviderReport, error) {
	return r.compiler.Prefetch(ctx, p, progress)
}

func (r *Coordinator) Events() []Event {
	r.log.mu.Lock()
	defer r.log.mu.Unlock()
	return append([]Event(nil), r.log.records...)
}

var _ ports.CoreService = (*Coordinator)(nil)
