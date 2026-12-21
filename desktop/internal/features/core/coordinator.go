// SPDX-License-Identifier: AGPL-3.0-only

package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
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
}

// Coordinator owns the kernel lifecycle state machine: compile, launch,
// hot reload, rollback, crash observation and proxy lease restoration.
type Coordinator struct {
	log          journal
	mu           sync.Mutex
	compiler     ports.ConfigCompiler
	supervisor   ports.Supervisor
	host         ports.HostNetwork
	catalog      ports.KernelCatalog
	Root, Assets string
	current      *instance
	generation   uint64
}

func New(compiler ports.ConfigCompiler, supervisor ports.Supervisor, host ports.HostNetwork, catalog ports.KernelCatalog, root, assets string) *Coordinator {
	return &Coordinator{
		log:      journal{file: openJournal(root)},
		compiler: compiler, supervisor: supervisor, host: host, catalog: catalog,
		Root: root, Assets: assets,
	}
}

func (r *Coordinator) Verify(ctx context.Context, p model.Profile, key string, cfg model.Settings) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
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
	switch {
	case old != nil && old.state.Phase == Running && old.state.Port == preferred:
	case old != nil && old.state.Phase == Running && old.state.Port != preferred:
		// Keep the fallback port chosen by the live process stable.
		cfg.Port = old.state.Port
	default:
		if _, e := model.AvailablePort(preferred); e != nil {
			if next, e := model.NextAvailablePort(preferred); e == nil {
				cfg.Port = next
			}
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
	if old != nil && old.state.Phase == Running && old.state.ProfileID == p.ID && old.state.Kernel == cfg.Kernel && old.state.Mode == cfg.Network && old.state.Port == cfg.Port && (old.state.Mode != model.Tun || old.spec.Tunnel == cfg.Tunnel) {
		err = r.reload(ctx, old, spec)
		if err != nil {
			r.log.record("异常", "热重载失败 · "+err.Error())
		} else {
			r.log.record("配置", "热重载完成")
		}
		return r.state(), err
	}
	if old != nil && old.state.Port != cfg.Port {
		if _, e := model.AvailablePort(cfg.Port); e != nil {
			return r.state(), fmt.Errorf("端口 %d 已被占用", cfg.Port)
		}
	}
	recoverOld := old != nil && old.state.Phase == Running
	if old != nil {
		if err = r.stop(); err != nil {
			r.log.record("异常", "停止旧内核失败 · "+err.Error())
			return r.state(), err
		}
	}
	if err = r.launch(ctx, spec); err != nil {
		r.log.record("异常", "启动内核或应用网络设置失败 · "+err.Error())
		if recoverOld && ctx.Err() == nil {
			restore, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if recovery := r.launch(restore, old.spec); recovery != nil {
				r.log.record("异常", "恢复旧内核失败 · "+recovery.Error())
				return r.state(), errors.Join(err, fmt.Errorf("恢复失败 · %w", recovery))
			}
		}
		return r.state(), err
	}
	if r.current != nil && r.current.state.Port != preferred {
		r.log.record("配置", fmt.Sprintf("端口 %d 已被占用，改用 %d", preferred, r.current.state.Port))
	}
	return r.state(), nil
}

func (r *Coordinator) launch(ctx context.Context, spec model.CoreSpec) error {
	proc, err := r.supervisor.Launch(ctx, spec, func(p ports.Process) {
		r.observed(p)
	})
	if err != nil {
		return err
	}
	applied := false
	if spec.State.Mode == model.System {
		if err := r.host.ApplyProxy(ctx, spec.State.Port); err != nil {
			_ = proc.Stop()
			return fmt.Errorf("应用系统代理失败 · %w", err)
		}
		applied = true
	}
	r.generation++
	state := spec.State
	state.Generation = r.generation
	state.Started = time.Now()
	state.Phase = Running
	r.current = &instance{spec: spec, state: state, proc: proc, proxyApplied: applied}
	r.log.record("内核", r.catalog.Label(r.Assets, state.Kernel)+" 已启动 · "+state.Mode)
	return nil
}

func (r *Coordinator) observed(proc ports.Process) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil || r.current.proc != proc {
		return
	}
	r.current.state.Phase = Failed
	r.log.record("异常", "内核意外退出")
	r.releaseProxy(r.current)
}

// reload keeps credentials and listeners stable inside the live process.
func (r *Coordinator) reload(ctx context.Context, old *instance, next model.CoreSpec) error {
	if err := old.proc.Reload(ctx, next.Config); err != nil {
		if !old.proc.Alive() {
			r.abandon(old)
		}
		return err
	}
	r.generation++
	old.spec.Config = next.Config
	old.spec.Tunnel = next.Tunnel
	old.state.Generation = r.generation
	return nil
}

// releaseProxy restores the system proxy only when this instance applied it.
func (r *Coordinator) releaseProxy(p *instance) {
	if !p.proxyApplied {
		return
	}
	p.proxyApplied = false
	_ = r.host.RestoreProxy(context.Background())
}

func (r *Coordinator) abandon(old *instance) {
	if r.current != old {
		return
	}
	r.current = nil
	r.log.record("内核", "停止运行")
	r.generation++
	r.releaseProxy(old)
}

func (r *Coordinator) stop() error {
	p := r.current
	if p == nil {
		return nil
	}
	r.current = nil
	r.log.record("内核", "停止运行")
	r.generation++
	if err := p.proc.Stop(); err != nil {
		r.releaseProxy(p)
		return err
	}
	r.releaseProxy(p)
	return nil
}

func (r *Coordinator) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stop()
}

func (r *Coordinator) state() State {
	if r.current == nil {
		return State{Phase: Idle, Generation: r.generation}
	}
	return r.current.state
}

func (r *Coordinator) Snapshot() State {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.state()
}

func (r *Coordinator) Inspect(ctx context.Context, p model.Profile, key string, cfg model.Settings) (Inspection, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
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
