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
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"
	"unicode/utf8"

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
	spec         model.CoreSpec
	state        model.State
	proc         ports.Process
	proxyApplied bool
	proxyPorts   model.ProxyPorts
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

func (r *Coordinator) Verify(ctx context.Context, p model.Profile, key string, cfg model.Settings) error {
	_, err := r.compiler.Compile(ctx, p, key, cfg, nil)
	return err
}

func (r *Coordinator) Start(ctx context.Context, p model.Profile, key string, cfg model.Settings) (State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	old := r.current
	spec, err := r.compiler.Compile(ctx, p, key, cfg, nil)
	if err != nil {
		r.log.record("异常", "运行配置编译或校验失败 · "+err.Error())
		return r.state(), err
	}
	if ctx.Err() != nil {
		return r.state(), ctx.Err()
	}
	// With auto-connect disabled the initial request is for CoreOnly.
	// A profile that enables TUN cannot run passively without rewriting
	// its YAML. Leave it idle until the user explicitly starts a mode.
	if old == nil && !cfg.AutoStart && cfg.Network == model.CoreOnly && model.UsesTun(spec.State.Mode) {
		return r.state(), nil
	}
	if old != nil && old.state.Phase == Running && old.state.ProfileID == p.ID && old.state.Kernel == spec.Kernel &&
		old.state.Mode == spec.State.Mode && old.spec.State.Port == spec.State.Port && old.spec.State.HTTPPort == spec.State.HTTPPort &&
		old.spec.State.SOCKSPort == spec.State.SOCKSPort && (!old.proxyApplied || old.spec.Proxy == spec.Proxy) &&
		canReload(old.spec, spec) {
		err = r.reload(ctx, old, spec)
		if err != nil {
			r.log.record("异常", "热重载失败 · "+err.Error())
		} else {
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
	keepProxy := recoverOld && old.proxyApplied && model.UsesSystemProxy(spec.State.Mode) &&
		old.spec.State.LocalProxyPorts() == spec.State.LocalProxyPorts() && old.spec.Proxy == spec.Proxy
	var keptPorts model.ProxyPorts
	if keepProxy {
		keptPorts = old.proxyPorts
	}
	if old != nil {
		if err = r.stop(keepProxy); err != nil {
			r.log.record("异常", "停止旧内核失败 · "+err.Error())
			return r.state(), err
		}
	}
	if err = r.launch(ctx, spec, keptPorts); err != nil {
		r.log.record("异常", "启动内核或应用网络设置失败 · "+err.Error())
		if recoverOld && ctx.Err() == nil {
			restore, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if recovery := r.launch(restore, old.spec, keptPorts); recovery != nil {
				r.log.record("异常", "恢复旧内核失败 · "+recovery.Error())
				err = errors.Join(err, fmt.Errorf("恢复失败 · %w", recovery))
			}
		}
		if keepProxy && r.current == nil {
			err = errors.Join(err, r.releaseProxy(old))
		}
		return r.state(), err
	}
	return r.state(), nil
}

func (r *Coordinator) launch(ctx context.Context, spec model.CoreSpec, keptPorts model.ProxyPorts) error {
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
	state := spec.State
	activePorts, probeErr := proc.ProxyPorts(ctx, state)
	if ctx.Err() != nil {
		return errors.Join(ctx.Err(), proc.Stop())
	}
	applied := model.UsesSystemProxy(state.Mode)
	appliedPorts := keptPorts
	if applied {
		if probeErr != nil {
			return errors.Join(probeErr, proc.Stop())
		}
		if !activePorts.Supports(spec.Proxy.Mode) ||
			(keptPorts.HTTP != 0 && keptPorts.HTTP != activePorts.HTTP) ||
			(keptPorts.SOCKS != 0 && keptPorts.SOCKS != activePorts.SOCKS) {
			return errors.Join(errors.New("本机系统代理没有可用的入站端口"), proc.Stop())
		}
		if keptPorts == (model.ProxyPorts{}) {
			if err := r.host.ApplyProxy(ctx, activePorts, spec.Proxy); err != nil {
				return errors.Join(fmt.Errorf("应用系统代理失败 · %w", err), proc.Stop())
			}
			appliedPorts = activePorts
		}
	}
	if state.Port == 0 {
		state.HTTPPort, state.SOCKSPort = activePorts.HTTP, activePorts.SOCKS
	}
	r.generation++
	state.Generation = r.generation
	state.Started = time.Now()
	state.Phase = Running
	_, state.Managed = proc.(ports.ManagedProcess)
	r.current = &instance{spec: spec, state: state, proc: proc, proxyApplied: applied, proxyPorts: appliedPorts}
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

// A runtime PUT updates proxies and rules, but cannot rebind the controller.
// Restart for changed listeners or credentials; never copy the old secret
// into the new document. The IPC path is a launch argument, not a YAML key.
func canReload(previous, next model.CoreSpec) bool {
	// The HTTP payload field is a UTF-8 string. Use stdin for non-UTF-8
	// profiles so neither apply nor rollback substitutes replacement runes.
	return utf8.Valid(previous.Config) && utf8.Valid(next.Config) && reflect.DeepEqual(previous.Launch, next.Launch)
}

func (r *Coordinator) reload(ctx context.Context, old *instance, next model.CoreSpec) error {
	if err := old.proc.Reload(ctx, next.Config); err != nil {
		if !old.proc.Alive() {
			r.abandon(old)
		}
		return err
	}
	r.generation++
	old.spec.Config = next.Config
	old.spec.Launch = next.Launch
	old.spec.State.SkipSelectionRestore = next.State.SkipSelectionRestore
	old.state.SkipSelectionRestore = next.State.SkipSelectionRestore
	old.state.Generation = r.generation
	r.publishState()
	return nil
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
	var activePorts model.ProxyPorts
	if enabled {
		activePorts, err = p.proc.ProxyPorts(ctx, p.spec.State)
		if err != nil {
			return p.state, err
		}
		if !activePorts.Supports(options.Mode) {
			return p.state, errors.New("本机系统代理没有可用的入站端口")
		}
		err = r.host.ApplyProxy(ctx, activePorts, options)
		if err != nil && p.proxyApplied {
			restore, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			rollback := r.host.ApplyProxy(restore, p.proxyPorts, p.spec.Proxy)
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
	p.proxyPorts = activePorts
	if enabled && p.state.Port == 0 {
		p.state.HTTPPort, p.state.SOCKSPort = activePorts.HTTP, activePorts.SOCKS
	}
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
