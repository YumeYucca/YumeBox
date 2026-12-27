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

package ui

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/egoist/mygo/ui"
)

func TestServiceChecksRespectMixedListener(t *testing.T) {
	a := &workspace{
		session: newSession("", ""), remote: NewSignal(false),
		local: NewSignal(model.State{}),
	}
	a.data.Set(proxy.NewSnapshot("direct", map[string]proxy.Node{}))
	for _, test := range []struct {
		host    string
		port    int
		onlyIPC bool
	}{
		{"127.0.0.1", 7890, false},
		{"127.0.0.1", 0, true},
		{"127.0.0.2", 7890, true},
		{"::1", 7890, true},
	} {
		a.local.Set(model.State{Phase: model.RunningPhase, Mode: model.CoreOnly, MixedHost: test.host, Port: test.port})
		route := a.serviceRoute()
		if route.controllerOnly() != test.onlyIPC || (route.port == 0) != test.onlyIPC {
			t.Fatalf("wrong probe path for %s:%d", test.host, test.port)
		}
	}
}

func TestBrowserExitIndependentOfNodeProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &workspace{
			session: newSession("", ""), background: t.Context(), remote: NewSignal(true),
			monitor: newMonitor(model.Defaults()),
		}
		route := func(group string) {
			a.group.Set(group)
			a.data.Set(proxy.NewSnapshot("rule", map[string]proxy.Node{
				group: {Type: "Selector", All: []proxy.Member{"REJECT"}, Now: "REJECT"},
			}))
		}
		var calls int
		var first context.Context
		release := make(chan struct{})
		v := ui.NewTester(func() {
			a.browser = &browserHost{view: ui.Current()}
			a.watchServiceChecks(func(ctx context.Context, port int) (string, string) {
				if port != 0 {
					t.Errorf("browser used local proxy port %d", port)
				}
				calls++
				if calls == 1 {
					first = ctx
					<-release
					return "192.0.2.1", "stale"
				}
				return "2001:db8::2", "AS64512 · Example"
			})
		}, 640, 480)
		defer v.Close()
		flush := func() {
			v.Frame()
			synctest.Wait()
			v.Frame()
		}
		flush()
		if calls != 0 {
			t.Fatal("checked without a route")
		}
		route("one")
		flush()
		if h := a.lastChecks.Peek(); calls != 1 || !h.Remote || !h.ExitPending || a.homeDelay.Peek() != nil {
			t.Fatalf("REJECT should only suppress the node probe: %+v", h)
		}
		route("one")
		flush()
		if calls != 1 {
			t.Fatal("same route repeated the exit check")
		}
		route("two")
		flush()
		if first.Err() == nil || calls != 2 {
			t.Fatal("switching groups did not replace the check")
		}
		close(release)
		flush()
		if h := a.lastChecks.Peek(); h.Exit != "2001:db8::2" || h.Operator != "AS64512 · Example" || h.ExitPending {
			t.Fatalf("stale check replaced the current exit: %+v", h)
		}
		a.data.Set(nil)
		flush()
		if a.lastChecks.Peek() != (serviceHistory{}) {
			t.Fatal("disconnect retained the last address")
		}
	})
}
