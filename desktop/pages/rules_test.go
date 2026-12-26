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

package pages

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const rulesTestInitial = `{"rules":[
	{"index":0,"type":"DOMAIN","payload":"z.example","proxy":"DIRECT","extra":{"hitCount":3}},
	{"index":1,"type":"DOMAIN","payload":"a.example","proxy":"DIRECT","size":5,"extra":{"hitCount":1,"missCount":2}},
	{"index":2,"type":"MATCH","payload":"readonly","proxy":"REJECT"}
]}`

func TestBrowserRuleWriteAfterSort(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width float32
		stale bool
	}{
		{"narrow", 390, false}, {"wide", 1024, false},
		{"stale narrow", 390, true}, {"stale wide", 1024, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reads, writes atomic.Int32
			var disabled atomic.Bool
			patch := make(chan map[string]bool, 1)
			gate := make(chan struct{})
			var releaseOnce sync.Once
			release := func() { releaseOnce.Do(func() { close(gate) }) }
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/rules":
					n := reads.Add(1)
					switch {
					case tc.stale && n >= 2:
						io.WriteString(w, `{"rules":[{"index":0,"type":"DOMAIN","payload":"a.example","proxy":"DIRECT","extra":{}},{"index":1,"type":"DOMAIN","payload":"replacement","proxy":"DIRECT","extra":{}}]}`)
					case disabled.Load():
						io.WriteString(w, `{"rules":[{"index":0,"type":"DOMAIN","payload":"z.example","proxy":"DIRECT","extra":{}},{"index":1,"type":"DOMAIN","payload":"a.example","proxy":"DIRECT","extra":{"disabled":true}}]}`)
					default:
						io.WriteString(w, rulesTestInitial)
					}
				case r.Method == http.MethodPatch && r.URL.Path == "/rules/disable":
					writes.Add(1)
					var payload map[string]bool
					if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					select {
					case patch <- payload:
					default:
					}
					select {
					case <-gate:
						disabled.Store(true)
						w.WriteHeader(http.StatusNoContent)
					case <-r.Context().Done():
					}
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(srv.Close)
			t.Cleanup(release)
			app := panelTestSession(t, srv.URL)
			view := rulesTestView(t, app.testPage("规则"), tc.width)
			awaitPanel(t, view, func() bool { return view.HasExactText("a.example") })
			if _, shown := view.Find("命中 / 未命中"); shown != (tc.width >= 610) {
				t.Fatalf("hits column visible = %v at width %v", shown, tc.width)
			}
			panelClick(t, view, "readonly")
			if _, ok := view.Find("启用规则"); ok {
				t.Fatal("read-only rule has an enable switch")
			}
			panelClick(t, view, "关闭")
			panelClick(t, view, "内容")
			first, firstShown := view.Find("a.example")
			last, lastShown := view.Find("z.example")
			if !firstShown || !lastShown || first.Y >= last.Y {
				t.Fatalf("alphabetically sorted rows out of order: a=%+v, z=%+v", first, last)
			}
			panelClick(t, view, "a.example")
			if !view.HasExactText("规则数量") || !view.HasExactText("5") || !view.Checked("启用规则 · a.example") {
				t.Fatalf("missing selected rule's count or confirmed state: %v", view.Texts())
			}
			panelClick(t, view, "启用规则 · a.example")
			if tc.stale {
				awaitPanel(t, view, func() bool {
					return view.HasText(controller.ErrRuleChanged.Error()) && view.HasExactText("replacement")
				})
				if writes.Load() != 0 || view.HasExactText("启用规则") {
					t.Fatal("stale rule was written or its selection remained open")
				}
				return
			}
			select {
			case body := <-patch:
				if len(body) != 1 || !body["1"] {
					t.Fatalf("expected disabling the controller's original index 1, got %v", body)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("no rule PATCH received")
			}
			if !view.Checked("启用规则 · a.example") {
				t.Fatal("switch changed before PATCH completed")
			}
			release()
			awaitPanel(t, view, func() bool {
				return reads.Load() == 3 && view.HasExactText("a.example") && !view.HasExactText("启用规则")
			})
			if reads.Load() != 3 || writes.Load() != 1 {
				t.Fatalf("expected load, revalidation, one PATCH and refresh; got %d GET, %d PATCH", reads.Load(), writes.Load())
			}
		})
	}
}

func TestBrowserRulesCancelRequestOnSessionReplacement(t *testing.T) {
	started, canceled, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
		close(canceled)
		<-release
		io.WriteString(w, rulesTestInitial)
	}))
	t.Cleanup(old.Close)
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	fresh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"rules":[{"type":"MATCH","payload":"fresh rules"}]}`)
	}))
	t.Cleanup(fresh.Close)
	a := panelTestSession(t, old.URL)
	b := panelTestSession(t, fresh.URL)
	current := ui.NewSignal(a)
	view := rulesTestView(t, func() {
		ui.DynamicOn(current.Get, func(active *session) { active.testPage("规则")() })
	}, 390)
	rulesTestSignal(t, started, "old controller never received the rules request")
	a.cancel()
	current.Set(b)
	view.Advance(16 * time.Millisecond)
	rulesTestSignal(t, canceled, "old controller's request was not canceled")
	unblock()
	awaitPanel(t, view, func() bool { return view.HasExactText("fresh rules") })
	if view.HasExactText("a.example") || view.HasExactText("z.example") {
		t.Fatal("replacement session displayed a rule from the canceled controller")
	}
}

func rulesTestView(t *testing.T, page func(), width float32) *ui.Tester {
	t.Helper()
	view := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(page)
	}, width, 768)
	t.Cleanup(view.Close)
	return view
}

func rulesTestSignal(t *testing.T, signal <-chan struct{}, message string) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(2 * time.Second):
		t.Fatal(message)
	}
}
