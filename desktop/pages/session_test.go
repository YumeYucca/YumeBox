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
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	desktop "github.com/YumeYucca/YumeBox/desktop/internal/ui"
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
		rect, _ := view.Find(label)
		t.Fatalf("click %q at %+v: %v; view: %v", label, rect, err, view.Texts())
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

func TestRouterUsesLocalService(t *testing.T) {
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.RawQuery != "" || r.FormValue("token") != "test" || r.FormValue("api") != "1" || r.FormValue("method") != "GET" {
			t.Error("missing authenticated LuCI bridge")
		}
		switch r.FormValue("path") {
		case "/configs":
			reads.Add(1)
			fmt.Fprint(w, `{"mode":"rule"}`)
		case "/proxies":
			fmt.Fprint(w, `{"proxies":{}}`)
		case "/connections":
			fmt.Fprint(w, `{"connections":[]}`)
		default:
			fmt.Fprint(w, "{}")
		}
	}))
	defer server.Close()
	var actions []string
	host := &Router{Endpoint: server.URL, Token: "test", Call: func(action string, draft Settings, done func(*RouterStatus, bool)) {
		actions = append(actions, action)
		if action == "proxy" && draft.ProxyEnabled != "0" {
			t.Errorf("expected pause, got %q", draft.ProxyEnabled)
		}
		done(&RouterStatus{Configured: true, Writable: true, Running: action == "start" || action == "proxy",
			ProxyActive: action == "start", Settings: Settings{Tun: "auto", LAN: "auto", Inbounds: Inbounds{TCPMode: "tproxy", UDPMode: "tproxy"}}}, false)
	}}
	v := ui.NewTester(func() { page("OpenWrt", "", host) }, 1024, 768)
	defer v.Close()
	awaitPanelText(t, v, "启动")
	panelClick(t, v, "首页")
	panelClick(t, v, "配置")
	awaitPanelText(t, v, "粘贴订阅链接")
	awaitPanelText(t, v, "导入")
	if _, ok := v.Find("混合端口"); ok {
		t.Fatal("router settings obscured the profile library")
	}
	panelClick(t, v, "配置")
	panelClick(t, v, "设置")
	awaitPanelText(t, v, "混合端口")
	if _, ok := v.Find("粘贴订阅链接"); ok {
		t.Fatal("subscription input on settings page")
	}
	panelClick(t, v, "首页")
	awaitPanelText(t, v, "启动")
	for _, label := range []string{"连接外部控制器", "控制器地址", "访问密钥", "连接控制器", "启用服务"} {
		if _, ok := v.Find(label); ok {
			t.Fatalf("router exposed remote control %q", label)
		}
	}
	if reads.Load() != 0 {
		t.Fatal("probed stopped core")
	}
	panelClick(t, v, "启动")
	awaitPanelText(t, v, "停止")
	awaitPanel(t, v, func() bool { return reads.Load() == 1 })
	for _, width := range []float32{320, 390, 499, 500, 1024} {
		v.MoveTo(ui.Point{X: 4, Y: 300})
		v.Resize(width, 768)
		v.Advance(time.Second)
		modes, ok := v.Find("运行模式")
		stop, found := v.Find("停止")
		if !ok || !found || modes.X+modes.W > stop.X || stop.X+stop.W > width-18 {
			t.Fatalf("%.0f: mode tabs %+v, stop button %+v", width, modes, stop)
		}
		if _, direct := v.Find("TUN"); !direct {
			button := "流量接管"
			if _, ok := v.Find(button); !ok {
				button = "运行模式"
			}
			panelClick(t, v, button)
			awaitPanelText(t, v, "TUN")
			awaitPanelText(t, v, "透明代理")
			if button == "运行模式" {
				for _, mode := range []string{"规则", "全局", "直连"} {
					awaitPanelText(t, v, mode)
				}
			}
			v.Key(0, ui.KeyEscape)
			v.Advance(time.Second)
		} else {
			awaitPanelText(t, v, "透明代理")
		}
	}
	panelClick(t, v, "首页")
	panelClick(t, v, "设置")
	awaitPanelText(t, v, "TUN 路由")
	for _, label := range []string{"内核服务", "运行状态", "DNS 查询", "查询域名", "展开", "收起"} {
		if _, ok := v.Find(label); ok {
			t.Fatalf("unexpected router control %q", label)
		}
	}
	panelClick(t, v, "首页")
	awaitPanelText(t, v, "停止")
	panelClick(t, v, "透明代理")
	awaitPanelText(t, v, "停止")
	panelClick(t, v, "停止")
	awaitPanelText(t, v, "启动")
	if fmt.Sprint(actions) != "[status start proxy stop]" {
		t.Fatal(actions)
	}
}

func clickSetting(t *testing.T, v *ui.Tester, name string) {
	t.Helper()
	for _, node := range v.Access().Nodes {
		if node.Role != ui.RoleText && node.Label == name {
			b := node.Bounds
			v.ClickAt(ui.Point{X: float32(b.X + b.W/2), Y: float32(b.Y + b.H/2)})
			v.Advance(100 * time.Millisecond)
			return
		}
	}
	t.Fatalf("missing setting %s", name)
}

func TestRouterFailureFloatsAboveSettings(t *testing.T) {
	const problem = "请填写 TProxy 端口，或在配置中指定 tproxy-port。"
	var applies int
	host := &Router{Call: func(action string, _ Settings, done func(*RouterStatus, bool)) {
		switch action {
		case "status":
			done(&RouterStatus{Writable: true, Configured: true}, false)
		case "save":
			applies++
			done(&RouterStatus{Problem: problem}, true)
		default:
			t.Fatal(action)
		}
	}}
	v := ui.NewTester(func() { page("OpenWrt", "", host) }, 1280, 860)
	defer v.Close()
	awaitPanelText(t, v, "启动")
	panelClick(t, v, "首页")
	panelClick(t, v, "设置")
	v.Advance(time.Second)
	before, ok := v.Find("启用透明代理")
	if !ok {
		t.Fatal("missing transparent proxy setting")
	}
	clickSetting(t, v, "启用透明代理")
	v.Key(0, ui.KeyDown)
	v.Key(0, ui.KeyEnter)
	awaitPanelText(t, v, problem)
	if after, _ := v.Find("启用透明代理"); after != before {
		t.Fatalf("error moved form: %+v -> %+v", before, after)
	}
	for _, width := range []float32{1280, 390, 320} {
		v.Resize(width, 860)
		v.Advance(time.Second)
		box, ok := v.Find(problem)
		close, found := v.Find("关闭")
		if !ok || !found || box.Y < 750 || box.Y+box.H > 840 || box.X < 18 ||
			close.X+close.W > width-18 || box.X+box.W > close.X || math.Abs(float64(box.X+close.X+close.W-width)) > 32 {
			t.Fatalf("width %.0f: misplaced feedback: message %+v close %+v", width, box, close)
		}
		if width == 320 && box.H < 24 {
			t.Fatalf("expected wrapped message, got %+v", box)
		}
	}
	panelClick(t, v, "关闭")
	if _, ok := v.Find(problem); ok || applies != 1 {
		t.Fatalf("dismissal left error visible or reapplied settings: %d", applies)
	}
}

func TestRouterTunnelSettings(t *testing.T) {
	current := Settings{
		Tun: "1", LAN: "auto", Stack: "mixed", Device: "yb0", MTU: "1400", StrictRoute: "0",
		DNSHijack: "any:53，tcp://any:53", RouteExclude: "10.0.0.0/8, fc00::/7",
	}
	var saved Settings
	saves := 0
	host := &Router{Call: func(action string, draft Settings, done func(*RouterStatus, bool)) {
		if action == "save" {
			saves++
			saved, current = draft, draft
		}
		done(&RouterStatus{Configured: true, Writable: true, Settings: current}, false)
	}}
	v := ui.NewTester(func() { page("OpenWrt", "", host) }, 1024, 2800)
	defer v.Close()
	awaitPanelText(t, v, "启动")
	panelClick(t, v, "首页")
	panelClick(t, v, "设置")
	for _, label := range []string{"透明代理", "TCP 模式", "UDP 模式", "TUN 虚拟网卡", "协议栈", "网卡名称", "MTU", "TUN 路由", "严格路由", "DNS 劫持", "排除路由", "入站端口"} {
		awaitPanelText(t, v, label)
	}
	for _, removed := range []string{"IPv4", "刷新", "恢复全部跟随", "保存并应用", "未生效", "内核默认", "已覆写", "透明代理接管中"} {
		if _, ok := v.Find(removed); ok {
			t.Fatal("unexpected action", removed)
		}
	}
	clickSetting(t, v, "MTU")
	v.Key(ui.Cmd, ui.KeyA)
	v.Type("1279")
	v.Advance(time.Second)
	awaitPanelText(t, v, "TUN MTU 范围为 1280–9000")
	v.Key(ui.Cmd, ui.KeyA)
	v.Type("14")
	v.Advance(300 * time.Millisecond)
	v.Type("50")
	v.Advance(400 * time.Millisecond)
	if saves != 0 {
		t.Fatal("loaded, invalid or partial MTU reached LuCI")
	}
	v.Advance(time.Second)
	if saves != 1 || saved.Stack != "mixed" || saved.Device != "yb0" || saved.MTU != "1450" || saved.StrictRoute != "0" ||
		saved.DNSHijack != "any:53,tcp://any:53" || saved.RouteExclude != "10.0.0.0/8,fc00::/7" {
		t.Fatalf("unexpected tunnel options: %+v, saves %d", saved, saves)
	}
	v.Key(ui.Cmd, ui.KeyA)
	v.Key(0, ui.KeyBackspace)
	v.Key(0, ui.KeyEnter)
	v.Advance(100 * time.Millisecond)
	if saves != 2 || saved.MTU != "" {
		t.Fatalf("cleared MTU did not inherit on Enter: %+v", saved)
	}
	clickSetting(t, v, "协议栈")
	panelClick(t, v, "gVisor")
	if saves != 3 || saved.Stack != "gvisor" {
		t.Fatalf("stack selection was not applied immediately: %+v", saved)
	}
	for _, width := range []float32{320, 369, 390, 412} {
		v.Resize(width, 844)
		v.Advance(time.Second)
		for _, label := range []string{"透明代理", "TUN 路由", "MTU", "严格路由", "DNS 劫持", "排除路由", "入站端口"} {
			box, ok := v.Find(label)
			if !ok || box.X < 0 || box.X+box.W > width {
				t.Fatalf("width %v, %s bounds %+v, found %v", width, label, box, ok)
			}
		}
	}
	// Find returns the first label, which can fit even when its field wraps.
	// Use a tall viewport so the accessibility tree includes every control.
	for _, width := range []float32{320, 369, 390, 412, 499, 500, 768, 879, 880, 1024, 1440, 1961} {
		v.Resize(width, 3000)
		v.Advance(time.Second)
		var right [2]float64
		var columns [2]int
		count := 0
		for _, node := range v.Access().Nodes {
			if node.Role == ui.RoleText {
				continue
			}
			switch node.Label {
			case "监听地址", "自动重定向", "自动检测出口接口", "包含接口", "排除接口", "启用透明代理", "虚拟网卡 (TUN)", "自动路由", "协议栈", "网卡名称", "MTU", "严格路由", "DNS 劫持", "排除路由",
				"局域网访问", "混合端口", "HTTP 端口", "SOCKS 端口", "TCP 模式", "UDP 模式", "TProxy 端口", "Redirect 端口",
				"路由器本机", "局域网设备", "IPv6":
				label, _ := v.Find(node.Label)
				b := node.Bounds
				col := 0
				if width >= 880 && label.X > width/2 {
					col = 1
				}
				if columns[col] == 0 {
					right[col] = b.X + b.W
				}
				columns[col]++
				if math.Abs(b.X+b.W-right[col]) > 1 || b.X < float64(label.X+label.W)+9 ||
					b.X+b.W > float64(width) || (width >= 880 && col == 0 && b.X+b.W >= float64(width)/2) {
					t.Fatalf("width %v: %s label %+v, field %+v", width, node.Label, label, b)
				}
				count++
			}
		}
		if count != 25 || (width >= 880 && columns != [2]int{13, 12}) {
			t.Fatalf("width %v: unexpected network fields %v", width, columns)
		}
		if saves != 3 {
			t.Fatal("layout change issued a save")
		}
	}
}

func TestRouterAutoApplySerializesAndKeepsNewerEdits(t *testing.T) {
	var calls []Settings
	var reply func(*RouterStatus, bool)
	host := &Router{Call: func(action string, draft Settings, finish func(*RouterStatus, bool)) {
		if action != "save" {
			t.Fatal(action)
		}
		calls = append(calls, draft)
		reply = finish
	}}
	var r *routerView
	v := ui.NewTester(func() {
		r = newRouter(host, func(k string) string { return k }, func(string, bool) {})
		r.state.Set(RouterStatus{Writable: true})
		r.settings(dashboard.Colors(false), newPanelLanguage("Zh", ""), false)
	}, 600, 1500)
	defer v.Close()
	clickSetting(t, v, "混合端口")
	v.Type("7890")
	v.Advance(time.Second)
	if len(calls) != 1 || calls[0].Port != "7890" {
		t.Fatal(calls)
	}
	v.Key(ui.Cmd, ui.KeyA)
	v.Type("8000")
	v.Advance(time.Second)
	v.Key(ui.Cmd, ui.KeyA)
	v.Type("8888")
	v.Advance(time.Second)
	if len(calls) != 1 {
		t.Fatal("overlapping requests", calls)
	}
	reply(&RouterStatus{Writable: true, Settings: calls[0]}, false)
	v.Advance(time.Second)
	if len(calls) != 2 || calls[1].Port != "8888" || r.port.Peek() != "8888" {
		t.Fatal("lost the last edit", calls)
	}
	reply(&RouterStatus{Problem: "端口占用"}, true)
	v.Advance(2 * time.Second)
	if len(calls) != 2 || r.baseline[r.port] != "7890" || r.failure.Peek() != "端口占用" {
		t.Fatal("failed update should not change the baseline or retry itself")
	}
	v.Key(ui.Cmd, ui.KeyA)
	v.Type("7890")
	v.Advance(time.Second)
	if len(calls) != 2 || r.failure.Peek() != "" {
		t.Fatal("reverting the field should clear the error without a reload")
	}
	r.state.Set(RouterStatus{Writable: false})
	r.port.Set("9999")
	r.applySettings()
	if len(calls) != 2 {
		t.Fatal("read-only settings reached LuCI")
	}
}

func TestNetworkModeSelection(t *testing.T) {
	var r *routerView
	var saved []Settings
	host := &Router{Call: func(action string, draft Settings, finish func(*RouterStatus, bool)) {
		if action != "save" || (draft.ProxyEnabled == "1" && draft.Tun != "0") {
			t.Fatal(action, draft)
		}
		saved = append(saved, draft)
		finish(&RouterStatus{Writable: true, ProfileTun: true, Settings: draft}, false)
	}}
	v := ui.NewTester(func() {
		r = newRouter(host, func(k string) string { return k }, func(string, bool) {})
		r.state.Set(RouterStatus{Writable: true, ProfileTun: true})
		r.loadSettings(Settings{Tun: "auto", Stack: "auto", MTU: "1400", Inbounds: Inbounds{TProxyPort: "7893"}}, nil)
	}, 900, 600)
	defer v.Close()
	change := func(field *ui.Signal[string], value, tun, proxy string) {
		t.Helper()
		n := len(saved)
		field.Set(value)
		r.chooseMode(field)
		v.Advance(time.Second)
		if len(saved) != n+1 || r.tun.Peek() != tun || r.inbound.enabled.Peek() != proxy ||
			saved[n].TProxyPort != "7893" || saved[n].MTU != "1400" || saved[n].Port != "" {
			t.Fatalf("unexpected change: %+v, error %q", saved, r.failure.Peek())
		}
	}
	change(r.inbound.enabled, "1", "0", "1")
	change(r.tun, "1", "1", "0")
	change(r.tun, "0", "0", "0")
	change(r.inbound.enabled, "1", "0", "1")
	change(r.tun, "auto", "auto", "0")
	r.loadSettings(Settings{Tun: "1", Inbounds: Inbounds{ProxyEnabled: "1"}}, nil)
	if r.tunEnabled() || r.tun.Peek() != "0" {
		t.Fatal("legacy dual-enabled settings displayed TUN as active")
	}
}

func TestNetworkShortcutAppliesOnceWithoutReplacingDraft(t *testing.T) {
	var r *routerView
	calls := 0
	host := &Router{Call: func(action string, draft Settings, finish func(*RouterStatus, bool)) {
		if action != "proxy" || draft.ProxyEnabled != "1" || draft.Tun != "0" {
			t.Fatal(action, draft)
		}
		calls++
		finish(&RouterStatus{Writable: true, Settings: Settings{Tun: "0", Inbounds: Inbounds{ProxyEnabled: "1"}}}, false)
	}}
	v := ui.NewTester(func() {
		r = newRouter(host, func(k string) string { return k }, func(string, bool) {})
		r.state.Set(RouterStatus{Writable: true})
		r.dialogs(dashboard.Colors(false))
		ui.Button("toggle").OnClick(func() { r.run("proxy") })
	}, 369, 758)
	defer v.Close()
	r.port.Set("8081")
	panelClick(t, v, "toggle")
	v.Advance(time.Second)
	if calls != 1 || r.busy() || r.port.Peek() != "8081" || r.tun.Peek() != "0" || r.inbound.enabled.Peek() != "1" {
		t.Fatal("shortcut did not apply once while preserving the draft")
	}
}

func TestRouterProfileLibrary(t *testing.T) {
	lib, err := DecodeLibrary(`{"Active":"a","Profiles":[{"ID":"a","Name":"Local"},{"ID":"b","Name":"example.org","Title":"base64:VGVzdA==","Remote":true,"Total":10737418240,"Download":3221225472}]}`)
	if err != nil || len(lib.Profiles) != 2 || !lib.remote["b"] || lib.Profiles[1].Name != "Test" {
		t.Fatalf("subscription metadata missing: %v", err)
	}
	var selected string
	host := &Router{Call: func(action string, draft Settings, done func(*RouterStatus, bool)) {
		if action == "select" {
			selected = draft.ID
		}
		done(&RouterStatus{Library: lib, Configured: true, Writable: true}, false)
	}}
	v := ui.NewTester(func() { page("OpenWrt", "", host) }, 1024, 720)
	defer v.Close()
	awaitPanelText(t, v, "启动")
	panelClick(t, v, "首页")
	panelClick(t, v, "配置")
	awaitPanelText(t, v, "Local")
	awaitPanelText(t, v, "Test")
	awaitPanelText(t, v, "7.00")
	panelClick(t, v, "Test")
	if selected != "b" {
		t.Fatal("profile card did not select its own id")
	}
	v.Resize(390, 844)
	v.Advance(time.Second)
	awaitPanelText(t, v, "导入")
	awaitPanelText(t, v, "Test")
}

func TestPanelNavigationAndManagement(t *testing.T) {
	var login atomic.Int32
	var applied atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version", "/dns/query":
			t.Errorf("Web settings made an unexpected request to %s", r.URL.Path)
			http.NotFound(w, r)
		case "/configs":
			if r.Method == http.MethodPut {
				var request struct{ Payload string }
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
					request.Payload != "rules:\n    - MATCH,DIRECT\nmode: global\n" || r.URL.Query().Get("force") != "true" {
					t.Errorf("unexpected override reload: %+v, %v", request, err)
					w.WriteHeader(400)
					return
				}
				applied.Store(true)
				w.WriteHeader(204)
				return
			}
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
	v := ui.NewTester(func() { page("Web", server.URL, nil) }, 390, 844)
	defer v.Close()
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatalf("click %q: %v (%v)", label, err, v.Texts())
		}
	}

	awaitPanelText(t, v, "访问密钥")
	if login.Load() != 0 {
		t.Fatal("first visit contacted the default address without a saved connection")
	}
	click("首页")
	v.Advance(time.Second)
	awaitPanelText(t, v, "服务检测")
	click("首页")
	v.Advance(time.Second)
	if _, ok := v.Find("配置"); ok {
		t.Fatal("standalone Web exposed the profile library tab")
	}
	click("代理")
	v.Advance(time.Second)
	awaitPanelText(t, v, "未连接")
	if _, ok := v.Find("访问密钥"); ok {
		t.Fatal("offline proxy tab duplicated the controller form")
	}
	click("连接外部控制器")
	awaitPanelText(t, v, "设置")
	awaitPanelText(t, v, "连接控制器")
	click("连接控制器")
	awaitPanelText(t, v, "服务检测")

	v.Resize(1024, 768)
	v.Advance(time.Second)
	click("首页")
	v.Advance(time.Second)
	click("代理")
	v.Advance(time.Second)
	awaitPanelText(t, v, "当前配置没有代理组")
	// The arrows must also skip the router-only library.
	click("覆写")
	v.Advance(time.Second)
	awaitPanelText(t, v, "原始配置 YAML")
	click("覆写 YAML")
	v.Type("mode: global")
	click("原始配置 YAML")
	v.Type("rules: [\"MATCH,DIRECT\"]")
	click("应用覆写")
	awaitPanelText(t, v, "覆写已应用")
	if !applied.Load() {
		t.Fatal("no override reload reached the controller")
	}
	click("代理")
	v.Advance(time.Second)
	click("代理")
	v.Advance(time.Second)
	click("设置")
	v.Advance(time.Second)
	for _, width := range []float32{1024, 390} {
		v.Resize(width, 844)
		v.Advance(time.Second)
		for _, label := range []string{"语言", "控制其他 Mihomo 实例", "控制器地址", "访问密钥", "断开"} {
			awaitPanelText(t, v, label)
		}
		for _, label := range []string{"运行状态", "刷新", "DNS 查询", "查询域名", "记录类型", "查询"} {
			if _, ok := v.Find(label); ok {
				t.Fatalf("unexpected connected Web control %q at width %g", label, width)
			}
		}
	}
	click("断开")
	awaitPanelText(t, v, "连接控制器")
	if login.Load() != 2 {
		t.Fatalf("reads=%d", login.Load())
	}
	click("连接控制器")
	awaitPanelText(t, v, "服务检测")
	awaitPanelText(t, v, "断开")
}

func TestWebControllerRememberAndForget(t *testing.T) {
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("missing controller credential")
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/configs":
			reads.Add(1)
			fmt.Fprint(w, `{"mode":"rule"}`)
		case "/proxies":
			fmt.Fprint(w, `{"proxies":{}}`)
		case "/connections":
			fmt.Fprint(w, `{"connections":[]}`)
		default:
			fmt.Fprint(w, "{}")
		}
	}))
	defer server.Close()
	var address, secret string
	var reconnect bool
	var saves int
	store := controllerStore{
		load: func(done func(string, string, bool)) { done(address, secret, reconnect) },
		save: func(a, s string, on bool) {
			saves++
			address, secret, reconnect = a, s, on
		},
	}
	open := func(defaultURL string) *ui.Tester {
		return ui.NewTester(func() {
			pageWithStore("Web", defaultURL, nil, newPanelLanguage("Zh", ""), store)
		}, 390, 844)
	}
	v := open(server.URL)
	awaitPanelText(t, v, "连接控制器")
	panelClick(t, v, "访问密钥")
	v.Type("fixture")
	panelClick(t, v, "连接控制器")
	awaitPanelText(t, v, "断开")
	v.Close()
	if saves != 1 || address != server.URL || secret != "fixture" || !reconnect {
		t.Fatal("confirmed login was not remembered on close")
	}
	v = open("http://127.0.0.1:1")
	awaitPanelText(t, v, "断开")
	if saves != 1 || reads.Load() != 2 {
		t.Fatal("automatic connection should reuse the stored login once")
	}
	panelClick(t, v, "断开")
	awaitPanelText(t, v, "访问密钥")
	v.Close()
	if saves != 2 || reconnect || secret != "" || address != server.URL {
		t.Fatal("manual disconnect should retain only the address")
	}
	v = open("http://127.0.0.1:1")
	defer v.Close()
	awaitPanelText(t, v, "连接控制器")
	if v.Checked("取消连接") || reads.Load() != 2 {
		t.Fatal("manual disconnect was ignored on reload")
	}
}

func TestWebFailedRestoreOpensSettings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	store := controllerStore{
		load: func(done func(string, string, bool)) { done(server.URL, "expired", true) },
		save: func(string, string, bool) { t.Error("failed login should not be saved") },
	}
	v := ui.NewTester(func() { pageWithStore("Web", "", nil, newPanelLanguage("Zh", ""), store) }, 390, 844)
	defer v.Close()
	awaitPanelText(t, v, "控制器拒绝访问，请检查密钥和权限")
	awaitPanelText(t, v, "控制器地址")
	awaitPanelText(t, v, "连接控制器")
}

func TestWebControllerSwitchCancelAndRetry(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var slow atomic.Bool
	slow.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if slow.Load() {
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-release:
			case <-r.Context().Done():
			}
		}
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	defer close(release)
	v := ui.NewTester(func() { page("Web", server.URL, nil) }, 320, 740)
	defer v.Close()
	awaitPanelText(t, v, "访问密钥")
	panelClick(t, v, "连接控制器")
	awaitPanel(t, v, func() bool { return len(started) > 0 })
	if !v.Checked("取消连接") {
		t.Fatal("pending connection did not turn the switch on")
	}
	panelClick(t, v, "取消连接")
	awaitPanelText(t, v, "连接控制器")
	if v.Checked("连接控制器") {
		t.Fatal("switch stayed on after cancellation")
	}
	slow.Store(false)
	panelClick(t, v, "连接控制器")
	awaitPanelText(t, v, "控制器返回 HTTP 502")
	if v.Checked("连接控制器") {
		t.Fatal("failed connection left the switch on")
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
				tab := ui.NewSignal(0)
				ui.TabPanels(tab, func() {
					old.run(old.pageContext(), func(context.Context) error { <-pageResult; return nil }, func(error) { result.Set("stale page") })
					ui.Button("切页").OnClick(func() { tab.Set(1) })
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

var body = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0))

func testDashboard(page *ui.Signal[string], browser *desktop.Browser) desktop.Dashboard {
	return desktop.Dashboard{
		Page: page, Tr: func(k string) string { return k },
		Browser:   func() *desktop.Browser { return browser },
		HomeTools: func(ui.Reader[dashboard.Layout]) {},
	}
}

func scrollPage(content func()) {
	d := testDashboard(ui.NewSignal("首页"), nil)
	d.Home = content
	d.Mount()
}

// Use the production shell, including its real toolbar width and insets.
func (a *session) testPage(name string) func() {
	return func() {
		page := ui.NewSignal(name)
		a.mount(page)
		d := testDashboard(page, a.monitor)
		d.Mount()
	}
}

func TestMobileRouterHeader(t *testing.T) {
	host := &Router{Call: func(action string, _ Settings, done func(*RouterStatus, bool)) {
		if action == "status" {
			done(&RouterStatus{Writable: true, Configured: true}, false)
		}
	}}
	var labelWidth float32
	v := ui.NewTester(func() {
		page("OpenWrt", "", host)
		labelWidth = ui.Current().ShapeText("导入配置", dashboard.PageTabFont(), 0).Width
	}, 320, 720)
	defer v.Close()
	awaitPanelText(t, v, "启动")
	if button, _ := v.Find("启动"); button.X+button.W > 320-18 {
		t.Fatalf("clipped power button on first frame: %+v", button)
	}
	panelClick(t, v, "启动")
	for _, width := range []float32{320, 360, 369, 390, 499, 500, 520} {
		v.MoveTo(ui.Point{X: 4, Y: 300})
		v.Resize(width, 720)
		v.Advance(time.Second)
		// Both the pending state and the longer import label must fit
		// alongside the icon, gap and horizontal padding.
		if button, ok := v.Find("启动中"); !ok || button.W < 16+5+16+labelWidth || button.X+button.W > width-18 {
			t.Fatalf("%.0f: clipped power button %+v, label width %.1f", width, button, labelWidth)
		}
		if width >= 500 {
			continue
		}
		panelClick(t, v, "首页")
		v.Advance(time.Second)
		right := float32(18)
		for _, tab := range []string{"首页", "代理", "配置", "覆写", "资源", "规则", "连接", "设置"} {
			box, ok := v.Find(tab)
			if !ok || box.X < right || box.X+box.W > width-18 || box.W < 32 || box.Y > 24 {
				t.Fatalf("%.0f: bad tab %s %+v", width, tab, box)
			}
			right = box.X + box.W
		}
		panelClick(t, v, "设置")
		v.Advance(time.Second)
		awaitPanelText(t, v, "混合端口")
		panelClick(t, v, "首页")
		v.Advance(time.Second)
	}
}

func TestSharedHeaderFitsWhileResizing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	for _, name := range []string{"连接", "日志", "代理"} {
		t.Run(name, func(t *testing.T) {
			a := panelTestSession(t, server.URL)
			a.data.Set(proxyPageSnapshot("old"))
			v := ui.NewTester(a.testPage(name), 320, 720)
			defer v.Close()
			for _, width := range []float32{320, 360, 369, 390, 499, 500, 560, 880, 1440, 320} {
				v.MoveTo(ui.Point{X: 4, Y: 300}) // Avoid matching a lingering tooltip.
				v.Resize(width, 720)
				v.Advance(time.Second)
				last := "暂停"
				if name == "代理" {
					last = "全部测速"
				}
				button, ok := v.Find(last)
				if !ok || button.W < 31 || button.X+button.W > width-18 || button.Y < 8 {
					t.Fatalf("%s outside toolbar at %.0f: %+v", last, width, button)
				}
				if width < 500 {
					picker, ok := v.Find(name)
					if !ok || picker.X < 18 || picker.W < 64 || picker.W > 96 {
						t.Fatalf("bad compact picker at %.0f: %+v", width, picker)
					}
				}
				if name == "代理" {
					continue
				}
				panelClick(t, v, "暂停")
				panelClick(t, v, "继续")
				if name == "连接" && width <= 390 {
					for _, label := range []string{"上传", "下载"} {
						cell := connectionTestFind(t, v, label)
						if cell.W < 70 {
							t.Fatalf("truncated %s at %.0f: %+v", label, width, cell)
						}
					}
				}
			}
		})
	}
}

func TestRouterDesktopPages(t *testing.T) {
	var geoUpdates atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.FormValue("token") != "fixture" {
			t.Error("unauthenticated request")
			w.WriteHeader(403)
			return
		}
		switch r.FormValue("path") {
		case "/configs":
			fmt.Fprint(w, `{"mode":"rule"}`)
		case "/proxies":
			fmt.Fprint(w, `{"proxies":{}}`)
		case "/geo":
			fmt.Fprint(w, `{"ASN.mmdb":1048576}`)
		case "/providers/rules":
			fmt.Fprint(w, `{"providers":{"example":{"vehicleType":"HTTP","ruleCount":23}}}`)
		case "/configs/geo":
			if r.FormValue("method") != "POST" || r.FormValue("body") != "" {
				t.Error("unexpected geo update request")
			}
			geoUpdates.Add(1)
			w.WriteHeader(204)
		default:
			fmt.Fprint(w, "{}")
		}
	}))
	defer server.Close()
	host := &Router{Endpoint: server.URL, Token: "fixture", Call: func(_ string, _ Settings, done func(*RouterStatus, bool)) {
		done(&RouterStatus{Running: true, Configured: true, Writable: true}, false)
	}}
	v := ui.NewTester(func() { page("OpenWrt", "", host) }, 1600, 900)
	defer v.Close()
	awaitPanelText(t, v, "停止")
	panelClick(t, v, "首页")
	v.Advance(time.Second)
	panelClick(t, v, "设置")
	awaitPanelText(t, v, "显示日志页面")
	panelClick(t, v, "显示日志页面")
	panelClick(t, v, "首页")
	v.Advance(time.Second)
	previous := "首页"
	for _, tc := range []struct{ page, search string }{{"代理", "搜索代理组或节点"}, {"资源", "搜索资源"}, {"规则", "搜索规则或策略"}, {"连接", "搜索主机、进程或代理链"}, {"日志", "搜索日志"}} {
		panelClick(t, v, previous)
		panelClick(t, v, tc.page)
		v.Advance(time.Second)
		awaitPanelText(t, v, tc.search)
		if _, found := v.Find("停止"); found {
			t.Fatalf("home controls leaked onto %s", tc.page)
		}
		if tc.page == "资源" {
			for _, label := range []string{"名称", "类型", "详情", "大小 / 数量", "来源 / 更新时间", "1.0 MiB", "example", "更新全部在线集合"} {
				awaitPanelText(t, v, label)
			}
			if v.HasText("暂无代理集合") {
				t.Fatal("empty provider category inserted into desktop table")
			}
			panelClick(t, v, "更新 · 地理数据 · ASN 数据库")
			if geoUpdates.Load() != 0 {
				t.Fatal("updated without confirmation")
			}
			panelClick(t, v, "更新")
			awaitPanel(t, v, func() bool { return geoUpdates.Load() == 1 })
		}
		previous = tc.page
	}
}
