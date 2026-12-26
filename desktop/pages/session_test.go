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
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func panelTestSession(t *testing.T, endpoint string) *session {
	t.Helper()
	client, err := controller.New(endpoint, "")
	if err != nil {
		t.Fatal(err)
	}
	a := newSession(client)
	t.Cleanup(a.cancel)
	return a
}

func panelClick(t *testing.T, view *ui.Tester, label string) {
	t.Helper()
	if err := view.Click(label); err != nil {
		t.Fatalf("click %q: %v; view: %v", label, err, view.Texts())
	}
	view.Advance(150 * time.Millisecond)
}

// Advance MyGo's clock while the loopback server runs on the real scheduler.
func awaitPanel(t *testing.T, v *ui.Tester, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatalf("panel did not reach expected state; visible: %v", v.Texts())
		}
		runtime.Gosched()
		v.Advance(100 * time.Millisecond)
	}
}

func awaitPanelText(t *testing.T, v *ui.Tester, label string) {
	t.Helper()
	awaitPanel(t, v, func() bool { _, ok := v.Find(label); return ok })
}

func TestPanelNavigationAndManagement(t *testing.T) {
	var login atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/configs":
			login.Add(1)
			fmt.Fprint(w, `{"mode":"rule"}`)
		case "/proxies":
			fmt.Fprint(w, `{"proxies":{}}`)
		case "/connections":
			fmt.Fprint(w, `{"connections":[]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	factories := 0
	factory := func() func() {
		factories++
		draft := ui.NewSignal("未编辑")
		return func() {
			ui.Text(draft)
			ui.Button("编辑").OnClick(func() { draft.Set("草稿") })
		}
	}
	v := ui.NewTester(func() { page("OpenWrt", server.URL, factory) }, 390, 844)
	defer v.Close()
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatalf("click %q: %v (%v)", label, err, v.Texts())
		}
	}
	if _, ok := v.Find("首页"); ok {
		t.Fatal("offline tabs")
	}
	click("编辑")
	click("连接")
	awaitPanelText(t, v, "首页")
	if _, ok := v.Find("编辑"); ok {
		t.Fatal("collapsed management is still mounted")
	}
	checkTabs := func(cols int) {
		t.Helper()
		var first ui.Rect
		for i, name := range []string{"首页", "代理", "连接", "规则", "资源", "日志"} {
			box, ok := v.Find(name)
			if i == 0 {
				first = box
			}
			if !ok || box.W < 40 || box.H <= 0 || (i < cols) != (box.Y == first.Y) || (i == cols && box.X != first.X) {
				t.Fatalf("tab %s geometry: %+v, first=%+v", name, box, first)
			}
		}
	}
	checkTabs(3)
	click("代理")
	awaitPanelText(t, v, "暂无代理组")
	v.Resize(1024, 768)
	checkTabs(6)
	click("路由器服务")
	awaitPanelText(t, v, "草稿")
	click("返回面板")
	awaitPanelText(t, v, "暂无代理组")
	click("断开")
	awaitPanelText(t, v, "草稿")
	if login.Load() != 1 || factories != 1 {
		t.Fatalf("reads=%d, management mounts=%d", login.Load(), factories)
	}
	click("连接")
	awaitPanelText(t, v, "运行模式")
}

func TestDashboardCoreStatusAndDNS(t *testing.T) {
	var queries atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version":
			fmt.Fprint(w, `{"version":"test-core"}`)
		case "/dns/query":
			queries.Add(1)
			if r.Method != http.MethodGet || r.URL.Query().Get("name") != "test.example" || r.URL.Query().Get("type") != "A" {
				t.Errorf("unexpected DNS request %s %s", r.Method, r.URL)
			}
			fmt.Fprint(w, `{"Status":0,"Answer":[{"type":1,"TTL":60,"data":"192.0.2.10"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	a := panelTestSession(t, server.URL)
	a.data.Set(proxyPageSnapshot("old"))
	a.metrics.Set(&traffic.Metrics{Memory: 32 << 20})
	view := proxyPageView(func() { scrollPage(a.dashboard) })
	defer view.Close()
	awaitPanelText(t, view, "内核版本  test-core")
	awaitPanelText(t, view, "内存 32.0 MiB")
	panelClick(t, view, "查询")
	awaitPanelText(t, view, "请输入域名，例如 example.org")
	panelClick(t, view, "查询域名")
	view.Type("test.example")
	panelClick(t, view, "查询")
	awaitPanelText(t, view, "A  192.0.2.10  ·  TTL 60 s")
	if queries.Load() != 1 {
		t.Fatalf("queries = %d", queries.Load())
	}
}

func TestLateControllerResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		oldClient, _ := controller.New("http://127.0.0.1:9090", "")
		newClient, _ := controller.New("http://127.0.0.1:9091", "")
		old, next := newSession(oldClient), newSession(newClient)
		defer next.cancel()
		result := ui.NewSignal("initial")
		pageResult, writeResult := make(chan struct{}), make(chan struct{})
		v := ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Text(result)
				ui.TabPanels(old.active, func() {
					old.run(old.pageContext(), func(context.Context) error { <-pageResult; return nil }, func(error) { result.Set("stale page") })
					ui.Button("切页").OnClick(func() { old.active.Set(1) })
				}, func() {
					old.write(func(context.Context) error { <-writeResult; return nil }, func(error) { result.Set("stale session") })
					ui.Button("重连").OnClick(func() {
						old.cancel()
						next.write(func(context.Context) error { return nil }, func(error) { result.Set(next.client.Endpoint()) })
					})
				})
			})
		}, 390, 844)
		defer v.Close()
		synctest.Wait()
		if err := v.Click("切页"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		close(pageResult)
		synctest.Wait()
		v.Frame()
		if result.Peek() != "initial" {
			t.Fatal(result.Peek())
		}
		if err := v.Click("重连"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		v.Frame()
		close(writeResult)
		synctest.Wait()
		v.Frame()
		if result.Peek() != newClient.Endpoint() {
			t.Fatal(result.Peek())
		}
	})
}
