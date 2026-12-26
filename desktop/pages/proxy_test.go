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
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func proxyPageSnapshot(exit string) *proxy.Snapshot {
	return &proxy.Snapshot{Mode: "rule", Groups: []string{"Choice", "Automated", "Nested"}, Proxies: map[string]proxy.Node{
		"Choice":    {Type: "Selector", Now: "other", All: []proxy.Member{"Nested", "other", "third"}},
		"Automated": {Type: "URLTest", Now: "Nested", All: []proxy.Member{"Nested", "auto-only"}},
		"Nested":    {Type: "Selector", Now: exit, All: []proxy.Member{"old", "new"}, History: []struct{ Delay int }{{71}}},
		"other":     {Type: "Direct"}, "third": {Type: "Direct"}, "auto-only": {Type: "Direct"},
		"old": {Type: "Direct"}, "new": {Type: "Direct"},
	}}
}

func proxyPageView(view func()) *ui.Tester {
	return ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(16)).Children(func() {
			ui.Column().Style(body, s.MaxWidth(880), s.Gap(10)).Children(view)
		})
	}, 390, 844)
}

func proxyPageClick(t *testing.T, view *ui.Tester, label string) {
	t.Helper()
	if err := view.Click(label); err != nil {
		t.Fatal(err)
	}
}

func proxyPageReceive[T any](t *testing.T, events <-chan T) T {
	t.Helper()
	select {
	case value := <-events:
		return value
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for controller request")
		var zero T
		return zero
	}
}

// Tester owns UI posts; render frames until the HTTP result is applied, not
// for an assumed network delay.
func proxyPageAwait(t *testing.T, view *ui.Tester, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("controller result did not reach the UI")
		}
		runtime.Gosched()
		view.Frame()
	}
}

func TestProxyBrowserColumns(t *testing.T) {
	a := newSession(nil)
	defer a.cancel()
	snap := proxyPageSnapshot("old")
	const long = "香港 - Extremely long proxy name 01"
	choice := snap.Proxies["Choice"]
	choice.All[0] = long
	snap.Proxies["Choice"] = choice
	snap.Proxies[long] = proxy.Node{Type: "Shadowsocks", History: []struct{ Delay int }{{1234}}}
	a.data.Set(snap)
	view := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
			dashboard.WindowPane(dashboard.Colors(false)).Style(s.Width(s.Fill)).Children(a.testPage("代理"))
		})
	}, 320, 844)
	defer view.Close()
	box := func(label string) ui.Rect {
		t.Helper()
		r, ok := view.Find(label)
		if !ok || r.W <= 0 || r.H <= 0 {
			t.Fatalf("missing %q: %+v", label, r)
		}
		return r
	}
	for _, width := range []float32{320, 360, 375, 390, 430, 480} {
		view.Resize(width, 844)
		left, right := box(long), box("other")
		if left.X != 20 || right.X+right.W != width-20 || left.Y != right.Y || right.X-left.X-left.W != 8 {
			t.Fatalf("width %.0f: card bounds %+v, %+v", width, left, right)
		}
		chip := box("测速 · Choice / " + long)
		if chip.X < left.X || chip.X+chip.W > left.X+left.W-8 {
			t.Fatalf("width %.0f: chip %+v outside card %+v", width, chip, left)
		}
	}
	view.Resize(1280, 844)
	left, right, below := box(long), box("auto-only"), box("old")
	if left.Y != right.Y || right.X < 640 || below.X != left.X || below.Y <= left.Y {
		t.Fatalf("unexpected group columns: %+v, %+v, %+v", left, right, below)
	}
	proxyPageClick(t, view, "Choice")
	view.Advance(time.Second)
	if third := box("third"); third.X != left.X || third.Y <= left.Y || box("old").Y <= below.Y || box("auto-only") != right {
		t.Fatalf("expanding left column moved its neighbor or failed to push down: %+v, %+v, %+v", third, box("old"), box("auto-only"))
	}
	view.Resize(360, 844)
	if box("third").Y <= box(long).Y || box("auto-only").Y <= box("third").Y {
		t.Fatal("returning to one column lost the expanded group or group order")
	}
	view.Resize(920, 430)
	panelClick(t, view, "显示选项")
	panelClick(t, view, "列表")
	view.Advance(time.Second)
	if box("auto-only").X < 460 || box("other").Y <= box(long).Y || box("third").Y <= box("other").Y {
		t.Fatal("wide list mode should stack members inside two group columns")
	}
	panelClick(t, view, "全部精简")
	view.Advance(time.Second)
	if _, ok := view.Find("third"); ok {
		t.Fatal("collapse all left an expanded row")
	}
}

func TestProxyPageFoldAndSearchAtBothWidths(t *testing.T) {
	a := newSession(nil)
	defer a.cancel()
	a.data.Set(proxyPageSnapshot("old"))
	view := proxyPageView(a.testPage("代理"))
	defer view.Close()
	for _, width := range []float32{390, 1024} {
		if width == 1024 {
			panelClick(t, view, "显示选项")
			panelClick(t, view, "列表")
		}
		view.Resize(width, 844)
		if _, ok := view.Find("third"); ok {
			t.Fatal("third member visible before group expansion")
		}
		proxyPageClick(t, view, "Choice")
		view.Advance(time.Second)
		if box, ok := view.Find("third"); !ok || box.W <= 0 || box.X < 16 || box.X+box.W > width-16 || box.Y+box.H > 844 {
			t.Fatalf("third member not in view at width %.0f: %+v", width, box)
		}
		proxyPageClick(t, view, "Choice")
	}
	proxyPageClick(t, view, "搜索代理组或节点")
	view.Type("Choice")
	if _, ok := view.Find("third"); !ok {
		t.Fatal("group search did not expose its folded member")
	}
	if _, ok := view.Find("auto-only"); ok {
		t.Fatal("group search retained unrelated members")
	}
	view.Type(" missing")
	if _, ok := view.Find("无结果"); !ok {
		t.Fatal("missing search empty state")
	}
	a.data.Set(&proxy.Snapshot{})
	view.Frame()
	if _, ok := view.Find("当前配置没有代理组"); !ok {
		t.Fatal("missing no-groups state")
	}
}

func TestProxyGroupActionsKeepUntestedMembers(t *testing.T) {
	a := newSession(nil)
	defer a.cancel()
	snap := proxyPageSnapshot("old")
	snap.Proxies["third"] = proxy.Node{History: []struct{ Delay int }{{0}}}
	a.data.Set(snap)
	view := proxyPageView(a.testPage("代理"))
	defer view.Close()
	awaitPanelText(t, view, "Nested")
	panelClick(t, view, "全部展开")
	awaitPanelText(t, view, "third")
	panelClick(t, view, "显示选项")
	panelClick(t, view, "隐藏超时")
	if _, ok := view.Find("third"); ok {
		t.Fatal("timed-out member still visible")
	}
	awaitPanelText(t, view, "other")
	panelClick(t, view, "显示选项")
	panelClick(t, view, "隐藏超时")
	awaitPanelText(t, view, "third")
	panelClick(t, view, "全部精简")
	view.Advance(time.Second)
	if _, ok := view.Find("third"); ok {
		t.Fatal("third member still visible after collapsing")
	}
}

func TestProxyPageProbesDeduplicateAndKeepConfirmedExit(t *testing.T) {
	probeStarted := make(chan string, 12)
	selected := make(chan string, 1)
	permitProbe, permitWrite := make(chan struct{}), make(chan struct{})
	var changed atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/configs":
			fmt.Fprint(w, `{"mode":"rule"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/proxies":
			exit := "old"
			if changed.Load() {
				exit = "new"
			}
			_ = json.NewEncoder(w).Encode(proxyPageSnapshot(exit))
		case r.Method == http.MethodPut && r.URL.Path == "/proxies/Nested":
			var body struct{ Name string }
			_ = json.NewDecoder(r.Body).Decode(&body)
			selected <- body.Name
			<-permitWrite
			changed.Store(true)
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/delay"):
			probeStarted <- r.URL.Path
			<-permitProbe
			if r.URL.Path == "/proxies/third/delay" {
				fmt.Fprint(w, `{"delay":0}`)
			} else {
				fmt.Fprint(w, `{"delay":42}`)
			}
		default:
			t.Errorf("unexpected controller request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	defer func() {
		for _, gate := range []chan struct{}{permitProbe, permitWrite} {
			select {
			case <-gate:
			default:
				close(gate)
			}
		}
	}()
	client, err := controller.New(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	a := newSession(client)
	defer a.cancel()
	a.data.Set(proxyPageSnapshot("old"))
	view := proxyPageView(a.testPage("代理"))
	defer view.Close()

	panelClick(t, view, "全部展开")
	view.Advance(time.Second)
	proxyPageClick(t, view, "other")     // Already selected.
	proxyPageClick(t, view, "auto-only") // Not a selector.
	proxyPageClick(t, view, "测速 · Choice / Nested")
	if a.monitor.Busy() {
		t.Fatal("a selected member, a non-selector member, or a chip issued a write")
	}
	if path := proxyPageReceive(t, probeStarted); path != "/proxies/Nested/delay" {
		t.Fatalf("node chip probed %q", path)
	}
	proxyPageClick(t, view, "本组测速 · Choice")
	seen := map[string]bool{"/proxies/Nested/delay": true}
	for range 2 {
		path := proxyPageReceive(t, probeStarted)
		if path != "/proxies/other/delay" && path != "/proxies/third/delay" || seen[path] {
			t.Fatalf("unexpected group probe %q", path)
		}
		seen[path] = true
	}
	proxyPageClick(t, view, "全部测速")
	for range 3 {
		path := proxyPageReceive(t, probeStarted)
		if path != "/proxies/auto-only/delay" && path != "/proxies/old/delay" && path != "/proxies/new/delay" || seen[path] {
			t.Fatalf("unexpected all-groups probe %q", path)
		}
		seen[path] = true
	}
	proxyPageClick(t, view, "new")
	if node := proxyPageReceive(t, selected); node != "new" {
		t.Fatalf("selected %q, want new", node)
	}
	if got := a.data.Peek().Proxies["Nested"].Now; got != "old" {
		t.Fatalf("selection changed before controller confirmation: %s", got)
	}
	close(permitWrite)
	proxyPageAwait(t, view, func() bool { return a.data.Peek().Proxies["Nested"].Now == "new" })
	close(permitProbe)
	proxyPageAwait(t, view, func() bool { return a.data.Peek().Proxies["other"].Delay() == 42 })
	snap := a.data.Peek()
	if p := snap.Proxies["Nested"]; p.Now != "new" || p.Delay() != 71 {
		t.Fatalf("measurement for old exit overwrote new exit: %+v", p)
	}
	select {
	case extra := <-probeStarted:
		t.Fatalf("duplicate probe: %q", extra)
	default:
	}
	if _, ok := view.Find("超时"); !ok {
		t.Fatal("completed zero delay is not displayed as a timeout")
	}
}

func TestProxyPageCancelsProbesOnTabChange(t *testing.T) {
	started, canceled := make(chan struct{}, 1), make(chan struct{}, 1)
	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/proxies/other/delay" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if requestCount.Add(1) == 1 {
			started <- struct{}{}
			<-r.Context().Done()
			canceled <- struct{}{}
			fmt.Fprint(w, `{"delay":99}`)
			return
		}
		fmt.Fprint(w, `{"delay":42}`)
	}))
	defer server.Close()
	client, err := controller.New(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	a := newSession(client)
	defer a.cancel()
	a.data.Set(proxyPageSnapshot("old"))
	tab := ui.NewSignal(0)
	view := proxyPageView(func() { ui.TabPanels(tab, a.testPage("代理"), func() { ui.Text("另一页") }) })
	defer view.Close()
	panelClick(t, view, "全部展开")
	view.Advance(time.Second)
	proxyPageClick(t, view, "测速 · Choice / other")
	proxyPageReceive(t, started)
	tab.Set(1)
	view.Frame()
	proxyPageReceive(t, canceled)
	if got := a.data.Peek().Proxies["other"].History; len(got) != 0 {
		t.Fatalf("canceled probe modified snapshot: %v", got)
	}
	tab.Set(0)
	view.Frame()
	panelClick(t, view, "全部展开")
	view.Advance(time.Second)
	proxyPageClick(t, view, "测速 · Choice / other")
	proxyPageAwait(t, view, func() bool { return a.data.Peek().Proxies["other"].Delay() == 42 })
}
