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
	"sync/atomic"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

type fakeCompiler struct{ seq atomic.Int32 }

func (f *fakeCompiler) Compile(_ context.Context, p model.Profile, _ string, cfg model.Settings, _ *model.Inspection) (model.CoreSpec, error) {
	n := f.seq.Add(1)
	endpoint := "ipc-first"
	if n > 1 {
		endpoint = "ipc-next"
	}
	raw, _ := json.Marshal(map[string]any{
		"external-controller": "127.0.0.1:19091",
		"secret":              "secret-1",
		"mixed-port":          cfg.Port,
	})
	return model.CoreSpec{
		Kernel: model.KernelAlpha,
		Config: raw,
		Proxy:  cfg.Proxy,
		State: model.State{
			Kernel: model.KernelAlpha, Phase: model.StartingPhase, ProfileID: p.ID,
			Endpoint: endpoint, Port: cfg.Port, Mode: cfg.Network,
		},
	}, nil
}
func (f *fakeCompiler) Inspect(context.Context, model.Profile, string, model.Settings) (model.Inspection, error) {
	return model.Inspection{}, nil
}
func (f *fakeCompiler) Prefetch(context.Context, model.Profile, func(int, int)) (model.ProviderReport, error) {
	return model.ProviderReport{}, nil
}

type fakeProc struct {
	alive      atomic.Bool
	reloadRaw  []byte
	reloadFail bool
	killOnFail bool
}

func (p *fakeProc) Alive() bool { return p.alive.Load() }
func (p *fakeProc) ProxyPorts(_ context.Context, state model.State) (model.ProxyPorts, error) {
	return state.LocalProxyPorts(), nil
}
func (p *fakeProc) Reload(_ context.Context, raw []byte) error {
	p.reloadRaw = append([]byte(nil), raw...)
	if p.reloadFail {
		if p.killOnFail {
			p.alive.Store(false)
		}
		return errors.New("reload failed")
	}
	return nil
}
func (p *fakeProc) Stop() error { p.alive.Store(false); return nil }

type fakeSupervisor struct {
	proc          *fakeProc
	prepareGate   chan struct{}
	prepareSignal chan struct{}
}

func (s *fakeSupervisor) Prepare(_ context.Context, _ model.CoreSpec) error {
	if s.prepareSignal != nil {
		close(s.prepareSignal)
	}
	if s.prepareGate != nil {
		<-s.prepareGate
	}
	return nil
}
func (s *fakeSupervisor) Launch(_ context.Context, _ model.CoreSpec, _ func(ports.Process)) (ports.Process, error) {
	s.proc.alive.Store(true)
	return s.proc, nil
}

type fakeHost struct{ applied, restored int }

func (h *fakeHost) ApplyProxy(context.Context, model.ProxyPorts, model.SystemProxySettings) error {
	h.applied++
	return nil
}
func (h *fakeHost) RestoreProxy(context.Context) error { h.restored++; return nil }
func (h *fakeHost) ProxyPending() bool                 { return false }

type fakeCatalog struct{}

func (fakeCatalog) Label(string, string, string) string    { return "Mihomo Alpha" }
func (fakeCatalog) List(string, string) []model.KernelInfo { return nil }
func (fakeCatalog) Download(context.Context, string, string, func(model.KernelProgress)) (string, error) {
	return "", nil
}
func (fakeCatalog) Import(string, string, string) error { return nil }
func (fakeCatalog) Remove(string, string) error         { return nil }

type inheritedTunCompiler struct{ fakeCompiler }

func (f *inheritedTunCompiler) Compile(ctx context.Context, p model.Profile, key string, cfg model.Settings, view *model.Inspection) (model.CoreSpec, error) {
	spec, err := f.fakeCompiler.Compile(ctx, p, key, cfg, view)
	spec.State.Mode = model.NetworkMode(model.UsesSystemProxy(cfg.Network), true)
	return spec, err
}

func TestDisabledAutoStartDoesNotActivateInheritedTun(t *testing.T) {
	proc := &fakeProc{}
	c := New(&inheritedTunCompiler{}, &fakeSupervisor{proc: proc}, &fakeHost{}, fakeCatalog{}, t.TempDir(), "")
	t.Cleanup(func() { _ = c.log.file.Close() })
	s := model.Defaults()
	s.AutoStart, s.Network = false, model.CoreOnly
	p := model.Profile{ID: "11111111-1111-4111-8111-111111111111", Content: []byte("tun: {enable: true}")}
	if state, err := c.Start(t.Context(), p, "", s); err != nil || state.Phase != Idle || proc.Alive() {
		t.Fatalf("startup activated TUN: phase=%s err=%v", state.Phase, err)
	}
	s.Network = model.Tun
	if state, err := c.Start(t.Context(), p, "", s); err != nil || state.Phase != Running || !proc.Alive() {
		t.Fatalf("manual start failed: phase=%s err=%v", state.Phase, err)
	}
}

func TestCoordinatorReloadPreservesControllerAndAbandonsDead(t *testing.T) {
	proc := &fakeProc{}
	host := &fakeHost{}
	c := New(&fakeCompiler{}, &fakeSupervisor{proc: proc}, host, fakeCatalog{}, t.TempDir(), "")
	t.Cleanup(func() { _ = c.log.file.Close() })
	p := model.Profile{ID: "11111111-1111-4111-8111-111111111111", Name: "P", Content: []byte("mode: rule\n")}
	cfg := model.Defaults()
	cfg.Network = model.System

	st, err := c.Start(context.Background(), p, "", cfg)
	if err != nil || st.Phase != Running {
		t.Fatalf("first Start failed: st=%+v err=%v", st, err)
	}

	// Second Start triggers hot-reload and must keep original controller endpoint/secret.
	st2, err := c.Start(context.Background(), p, "", cfg)
	if err != nil || st2.Phase != Running || st2.Endpoint != st.Endpoint {
		t.Fatalf("reload failed: st=%+v err=%v", st2, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(proc.reloadRaw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["external-controller"] != "127.0.0.1:19091" || doc["secret"] != "secret-1" {
		t.Fatalf("reload overwrote controller credentials: %+v", doc)
	}

	// Failed reload that kills process must abandon instance and restore host proxy.
	proc.reloadFail, proc.killOnFail = true, true
	st3, err := c.Start(context.Background(), p, "", cfg)
	if err == nil || st3.Phase != Idle {
		t.Fatalf("expected Idle after dead reload, got st=%+v err=%v", st3, err)
	}
	if host.restored != 1 {
		t.Fatalf("expected proxy restore count 1, got %d", host.restored)
	}
}

func TestCoordinatorSnapshotDoesNotBlockOnPrepare(t *testing.T) {
	gate := make(chan struct{})
	entered := make(chan struct{})
	sup := &fakeSupervisor{proc: &fakeProc{}, prepareGate: gate, prepareSignal: entered}
	c := New(&fakeCompiler{}, sup, &fakeHost{}, fakeCatalog{}, t.TempDir(), "")
	t.Cleanup(func() { _ = c.log.file.Close() })
	p := model.Profile{ID: "11111111-1111-4111-8111-111111111111", Name: "P", Content: []byte("mode: rule\n")}
	cfg := model.Defaults()
	cfg.Network = model.CoreOnly

	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = c.Start(context.Background(), p, "", cfg)
	}()
	<-entered

	snapDone := make(chan State, 1)
	go func() { snapDone <- c.Snapshot() }()
	select {
	case st := <-snapDone:
		if st.Phase != Idle {
			t.Fatalf("unexpected phase during prepare: %v", st.Phase)
		}
	case <-time.After(time.Second):
		t.Fatal("Snapshot blocked while Start was waiting in Prepare")
	}
	close(gate)
	<-done
}

func TestChangedExternalControllerRequiresRestart(t *testing.T) {
	base := model.CoreSpec{Config: []byte("mode: direct\n")}
	for _, fields := range []model.LaunchSettings{
		{Controller: "127.0.0.1:9090"}, {ControllerCORS: map[string]any{"allow-origins": []string{"*"}}},
		{ControllerTLS: "127.0.0.1:8443"}, {Secret: "changed"}, {TLS: map[string]any{"certificate": "changed"}}, {UI: "changed"},
	} {
		changed := model.CoreSpec{Config: base.Config, Launch: fields}
		if canReload(base, changed) || canReload(changed, base) {
			t.Fatal("controller change ignored on reload")
		}
	}
	if canReload(base, model.CoreSpec{Config: []byte{0xff}}) || !canReload(base, model.CoreSpec{Config: []byte("rules: []")}) {
		t.Fatal("incorrect hot reload decision")
	}
}
