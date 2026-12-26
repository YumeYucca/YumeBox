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
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/egoist/mygo/ui"
)

func TestResourcesUpdateTheSelectedKindAndKeepPartialResults(t *testing.T) {
	var (
		ruleReads, proxyReads, snapshotReads atomic.Int32
		breakRuleRelist                      atomic.Bool
		mu                                   sync.Mutex
		writes                               []string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /providers/proxies":
			proxyReads.Add(1)
			io.WriteString(w, `{"providers":{"shared":{"vehicleType":"hTtP"},"LocalFile":{"vehicleType":"File"}}}`)
		case "GET /providers/rules":
			if ruleReads.Add(1) == 1 || breakRuleRelist.Load() {
				http.Error(w, "raw controller body", http.StatusBadGateway)
				return
			}
			io.WriteString(w, `{"providers":{"shared":{"vehicleType":"HTTP","behavior":"domain","ruleCount":8},"LocalInline":{"vehicleType":"Inline"}}}`)
		case "GET /configs":
			snapshotReads.Add(1)
			io.WriteString(w, `{"mode":"rule"}`)
		case "GET /proxies":
			io.WriteString(w, `{"proxies":{}}`)
		default:
			if r.Method == http.MethodPut {
				mu.Lock()
				writes = append(writes, r.URL.Path)
				first := len(writes) == 1
				mu.Unlock()
				if first {
					http.Error(w, "raw controller body", http.StatusBadGateway)
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	a := panelTestSession(t, server.URL)
	view := ui.NewTester(a.resourcesPage, 390, 680)
	defer view.Close()

	awaitPanel(t, view, func() bool {
		return view.HasText("规则集合 · 读取失败") && view.HasExactText("LocalFile") && view.HasExactText("更新 · 代理集合 · shared")
	})
	if view.HasText("raw controller body") || view.HasText("更新 · 代理集合 · LocalFile") || view.HasText("更新 · 规则集合 · shared") {
		t.Fatalf("unexpected partial resource display: %v", view.Texts())
	}
	_ = view.Click("更新全部在线集合")
	if a.busy.Peek() {
		t.Fatal("batch update started before both lists loaded")
	}
	panelClick(t, view, "重试 · 规则集合")
	awaitPanel(t, view, func() bool {
		return view.HasExactText("LocalInline") && view.HasExactText("更新 · 规则集合 · shared")
	})
	if view.HasText("更新 · 规则集合 · LocalInline") {
		t.Fatal("inline rules expose an update action")
	}

	panelClick(t, view, "更新 · 规则集合 · shared")
	awaitPanel(t, view, func() bool { return view.HasText("规则集合 · 更新失败") })
	if view.HasText("列表已过期") || !view.HasExactText("LocalInline") || !view.HasExactText("更新 · 规则集合 · shared") {
		t.Fatalf("failed update dropped the successful re-list: %v", view.Texts())
	}
	if rev := a.inspectionRev.Peek(); rev != 1 {
		t.Errorf("规则集合 update did not invalidate cached rules: revision %d", rev)
	}

	view.Resize(1024, 680)
	if err := view.Focus("搜索资源"); err != nil {
		t.Fatal(err)
	}
	view.Type("LocalFile")
	view.Advance(0)
	if !view.HasExactText("LocalFile") || view.HasExactText("shared") {
		t.Fatalf("resource search did not narrow results: %v", view.Texts())
	}
	breakRuleRelist.Store(true)
	panelClick(t, view, "更新全部在线集合")
	awaitPanel(t, view, func() bool { return view.HasText("列表已过期") })
	if state := a.providerItems.Peek()[providers.Rules]; !state.Stale || len(state.Items) != 2 {
		t.Fatalf("failed listing did not preserve the last rule providers: %+v", state)
	}
	_ = view.Click("更新全部在线集合")
	if a.busy.Peek() {
		t.Fatal("batch update started with an expired list")
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []string{"/providers/rules/shared", "/providers/proxies/shared", "/providers/rules/shared"}; !slices.Equal(writes, want) {
		t.Errorf("provider writes = %v, want %v", writes, want)
	}
	if p, r, snap := proxyReads.Load(), ruleReads.Load(), snapshotReads.Load(); p != 2 || r != 4 || snap != 2 {
		t.Errorf("provider proxy/rule and snapshot reads = %d/%d and %d, want 2/4 and 2", p, r, snap)
	}
}

func TestResourcesDiscardOldPageAndSessionReads(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "tab change"
		if replace {
			name = "reconnect"
		}
		t.Run(name, func(t *testing.T) {
			started := make(chan struct{})
			canceled := make(chan struct{})
			release := make(chan struct{})
			returned := make(chan struct{})
			var releaseOnce sync.Once
			releaseOld := func() { releaseOnce.Do(func() { close(release) }) }
			var reads atomic.Int32
			old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/providers/proxies" {
					io.WriteString(w, `{"providers":{}}`)
					return
				}
				if reads.Add(1) != 1 {
					io.WriteString(w, `{"providers":{"CurrentProvider":{"vehicleType":"File"}}}`)
					return
				}
				close(started)
				<-r.Context().Done()
				close(canceled)
				<-release
				io.WriteString(w, `{"providers":{"LateProvider":{"vehicleType":"HTTP"}}}`)
				close(returned)
			}))
			defer old.Close()
			defer releaseOld()
			previous := panelTestSession(t, old.URL)
			current := ui.NewSignal(previous)
			show := ui.NewSignal(true)
			view := ui.NewTester(func() {
				ui.Show(show, func() { current.Peek().resourcesPage() })
			}, 1024, 680)
			defer view.Close()
			resourceTestReceive(t, started)
			show.Set(false)
			view.Advance(0)
			if replace {
				previous.cancel()
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/providers/proxies" {
						io.WriteString(w, `{"providers":{"CurrentProvider":{"vehicleType":"File"}}}`)
					} else {
						io.WriteString(w, `{"providers":{}}`)
					}
				}))
				defer srv.Close()
				next := panelTestSession(t, srv.URL)
				current.Set(next)
			}
			resourceTestReceive(t, canceled)
			show.Set(true)
			awaitPanel(t, view, func() bool { return view.HasExactText("CurrentProvider") })
			releaseOld()
			resourceTestReceive(t, returned)
			view.Advance(0)
			if view.HasText("LateProvider") || !view.HasExactText("CurrentProvider") {
				t.Fatalf("old response replaced the current data: %v", view.Texts())
			}
		})
	}
}

func resourceTestReceive(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for provider request")
	}
}
