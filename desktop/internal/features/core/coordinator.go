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
	spec  model.CoreSpec
	state model.State
	proc  ports.Process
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
	spec, err := r.compiler.Compile(ctx, p, key, cfg, false, nil)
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

func (r *Coordinator) Start(ctx context.Context, p model.Profile, key string, cfg model.Settings, preview bool) (State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	old := r.current
	spec, err := r.compiler.Compile(ctx, p, key, cfg, preview, nil)
	if err != nil {
		r.log.record("异常", "运行配置编译或校验失败")
		return r.state(), err
	}
	if ctx.Err() != nil {
		return r.state(), ctx.Err()
	}
	if old != nil && old.state.Phase == Running && old.state.ProfileID == p.ID && old.state.Preview == preview && old.state.Kernel == cfg.Kernel && old.state.Mode == cfg.Network && old.state.Port == cfg.Port && (old.state.Mode != model.Tun || old.spec.Tunnel == cfg.Tunnel) {
		err = r.reload(ctx, old, spec)
		if err != nil {
			r.log.record("异常", "热重载失败")
		} else {
			r.log.record("配置", "热重载完成")
		}
		return r.state(), err
	}
	if old != nil && !preview && (old.state.Preview || old.state.Port != cfg.Port) {
		if _, e := model.AvailablePort(cfg.Port); e != nil {
			return r.state(), fmt.Errorf("端口 %d 已被占用", cfg.Port)
		}
	}
	if old != nil {
		if err = r.stop(); err != nil {
			return r.state(), err
		}
	}
	if err = r.launch(ctx, spec); err != nil {
		r.log.record("异常", "启动内核或应用网络设置失败")
		if old != nil && old.state.Phase == Running && ctx.Err() == nil {
			restore, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if recovery := r.launch(restore, old.spec); recovery != nil {
				return r.state(), errors.Join(err, fmt.Errorf("恢复失败 · %w", recovery))
			}
		}
		return r.state(), err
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
	if !spec.State.Preview && spec.State.Mode == model.System {
		if err := r.host.ApplyProxy(ctx, spec.State.Port); err != nil {
			_ = proc.Stop()
			return err
		}
	}
	r.generation++
	state := spec.State
	state.Generation = r.generation
	state.Started = time.Now()
	state.Phase = Running
	r.current = &instance{spec: spec, state: state, proc: proc}
	if state.Preview {
		r.log.record("内核", "预览就绪")
	} else {
		r.log.record("内核", r.catalog.Label(r.Assets, state.Kernel)+" 已启动 · "+state.Mode)
	}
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
	if !r.current.state.Preview && r.current.state.Mode == model.System {
		_ = r.host.RestoreProxy(context.Background())
	}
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
	old.state.Generation = r.generation
	return nil
}

func (r *Coordinator) abandon(old *instance) {
	if r.current != old {
		return
	}
	r.current = nil
	r.log.record("内核", "停止运行")
	r.generation++
	if !old.state.Preview && old.state.Mode == model.System {
		_ = r.host.RestoreProxy(context.Background())
	}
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
		return err
	}
	if !p.state.Preview && p.state.Mode == model.System {
		return r.host.RestoreProxy(context.Background())
	}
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

func (r *Coordinator) Prefetch(ctx context.Context, p model.Profile, disabled bool, progress func(int, int)) (ProviderReport, error) {
	return r.compiler.Prefetch(ctx, p, disabled, progress)
}

func (r *Coordinator) Events() []Event {
	r.log.mu.Lock()
	defer r.log.mu.Unlock()
	return append([]Event(nil), r.log.records...)
}

var _ ports.CoreService = (*Coordinator)(nil)
