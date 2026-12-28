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
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/locale"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestRouterLanguages(t *testing.T) {
	reads := 0
	host := &Router{Call: func(action string, _ Settings, done func(*RouterStatus, bool)) {
		if action == "status" {
			reads++
			done(&RouterStatus{Writable: true, Configured: true}, false)
		}
	}}
	l := newPanelLanguage(locale.FromTag("zh-TW"), "invalid")
	v := ui.NewTester(func() { pageWithLanguage("OpenWrt", "", host, l) }, 320, 800)
	defer v.Close()
	awaitPanelText(t, v, "啟動")
	panelClick(t, v, "啟動")
	for _, code := range panelLanguages[1:] {
		l.choice.Set(code)
		tr := func(key string) string { return locale.Text(code, key) }
		for _, width := range []float32{320, 390, 500} {
			v.MoveTo(ui.Point{X: 4, Y: 300})
			v.Resize(width, 800)
			v.Advance(time.Second)
			power, ok := v.Find(tr("启动中"))
			modes, found := v.Find(tr("运行模式"))
			if !ok || !found || power.X+power.W > width-18 || modes.X+modes.W > power.X {
				t.Fatalf("%s at %.0f: modes %+v, power %+v", code, width, modes, power)
			}
		}
		v.Resize(320, 800)
		v.Advance(time.Second)
		panelClick(t, v, tr("首页"))
		v.Advance(time.Second)
		for _, title := range dashboard.PageTitles() {
			if title == "日志" {
				if _, ok := v.Find(tr(title)); ok {
					t.Fatalf("%s: logs should be hidden by default", code)
				}
				continue
			}
			if _, ok := v.Find(tr(title)); !ok {
				t.Fatalf("%s: missing tab %q", code, tr(title))
			}
		}
		panelClick(t, v, tr("设置"))
		v.Advance(time.Second)
		for _, key := range []string{"语言", "启用透明代理", "入站端口", "TUN 虚拟网卡", "TUN 路由"} {
			awaitPanelText(t, v, tr(key))
		}
		if code == "Ru" || code == "En" {
			for _, label := range v.Texts() {
				if strings.ContainsFunc(label, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
					t.Fatalf("%s: untranslated settings label %q", code, label)
				}
			}
		}
		panelClick(t, v, tr("显示日志页面"))
		panelClick(t, v, tr("设置"))
		v.Advance(time.Second)
		if _, ok := v.Find(tr("日志")); !ok {
			t.Fatalf("%s: enabled logs missing from navigation", code)
		}
		panelClick(t, v, tr("覆写"))
		awaitPanelText(t, v, tr("默认覆写"))
		awaitPanelText(t, v, tr("防止 DNS 泄露"))
		awaitPanelText(t, v, tr("添加直连规则"))
		panelClick(t, v, tr("覆写"))
		v.Advance(time.Second)
		panelClick(t, v, tr("设置"))
		awaitPanelText(t, v, tr("显示日志页面"))
		panelClick(t, v, tr("显示日志页面"))
		panelClick(t, v, tr("首页"))
		v.Advance(time.Second)
	}
	if reads != 1 {
		t.Fatalf("language changes triggered %d status reads", reads)
	}
}

func TestRouterWidePowerLabel(t *testing.T) {
	const label = "Import configuration"
	tr := func(key string) string {
		if key == "面板导入配置" {
			return label
		}
		return locale.Text("En", key)
	}
	opened := false
	v := ui.NewTester(func() {
		pal := dashboard.Colors(false)
		r := newRouter(nil, tr, nil)
		r.state.Set(RouterStatus{Writable: true})
		layout := ui.NewMemo(func() dashboard.Layout { return dashboard.Layout{Tools: ui.Current().Size().Get().Width} })
		tabs := dashboard.Tabs{Tr: tr}
		tabs.HomeToolbar(pal, func() *proxy.Snapshot { return nil }, r.busy, nil, func() {
			r.toolbar(pal, layout, func() { opened = true }, nil, nil)
		})
	}, 210, 64)
	defer v.Close()
	for _, width := range []float32{210, 400, 210} {
		v.Resize(width, 64)
		v.Advance(time.Second)
		modes, ok := v.Find(tr("运行模式"))
		power, found := v.Find(label)
		if !ok || !found || modes.X+modes.W+dashboard.MinModeGap > power.X || power.X+power.W > width {
			t.Fatalf("%.0f: modes %+v, power %+v", width, modes, power)
		}
	}
	panelClick(t, v, label)
	if !opened {
		t.Fatal("narrow import button did not open configuration")
	}
}

func TestOfflineAboutAtEndOfSettings(t *testing.T) {
	const version = "1.2.3-n.abcdef12 (12345)"
	defer mygo.App.SetVersion(mygo.App.Version())
	defer mygo.App.SetName(mygo.App.Name())
	mygo.App.SetVersion(version)
	for _, platform := range []string{"Web", "OpenWrt"} {
		t.Run(platform, func(t *testing.T) {
			var host *Router
			last := "访问密钥"
			if platform == "OpenWrt" {
				last = "TUN 路由"
				host = &Router{Call: func(_ string, _ Settings, done func(*RouterStatus, bool)) {
					done(&RouterStatus{Writable: true}, false)
				}}
			}
			name := "YumeBox · " + platform
			mygo.App.SetName(name)
			l := newPanelLanguage("Zh", "System")
			v := ui.NewTester(func() { pageWithLanguage(platform, "", host, l) }, 320, 720)
			defer v.Close()
			if host != nil {
				panelClick(t, v, "首页")
				v.Advance(time.Second)
				panelClick(t, v, "设置")
			}
			for _, code := range panelLanguages[1:] {
				l.choice.Set(code)
				tr := func(key string) string { return locale.Text(code, key) }
				for _, width := range []float32{320, 390, 500, 1280} {
					v.Resize(width, 720)
					v.Advance(time.Second)
					v.Scroll(ui.Point{X: width * 0.75, Y: 350}, 0, 4000)
					v.Advance(time.Second)
					before, ok := v.Find(tr(last))
					about, found := v.Find(tr("关于"))
					if !ok || !found || about.Y < before.Y+before.H || about.Y < 50 {
						t.Fatalf("%s at %.0f: last setting %+v, about %+v", code, width, before, about)
					}
					for _, label := range []string{name, tr("版本") + " " + version, tr("源代码"), "GitHub Issues"} {
						box, ok := v.Find(label)
						if !ok || box.X < 9 || box.X+box.W > width-9 || box.Y < about.Y+about.H || box.Y+box.H > 720 {
							t.Fatalf("%s at %.0f: %s not visible: %+v, texts %v", code, width, label, box, v.Texts())
						}
					}
				}
			}
		})
	}
}

func TestWebSettingsNavigation(t *testing.T) {
	l := newPanelLanguage("Zh", "System")
	v := ui.NewTester(func() { pageWithLanguage("Web", "http://127.0.0.1:9090", nil, l) }, 320, 844)
	defer v.Close()
	panelClick(t, v, "首页")
	v.Advance(time.Second)
	for _, code := range panelLanguages[1:] {
		l.choice.Set(code)
		tr := func(key string) string { return locale.Text(code, key) }
		for _, width := range []float32{320, 390, 500, 1280} {
			v.Resize(width, 844)
			v.Advance(time.Second)
			panelClick(t, v, tr("首页"))
			v.Advance(time.Second)
			if _, ok := v.Find(tr("配置")); ok {
				t.Fatalf("%s at %.0f: profile library in Web navigation", code, width)
			}
			gear, ok := v.Find(tr("设置"))
			if !ok || gear.W < 30 || gear.X+gear.W > width-9 {
				t.Fatalf("%s at %.0f: settings clipped: %+v", code, width, gear)
			}
			panelClick(t, v, tr("设置"))
			v.Advance(time.Second)
			for _, key := range []string{"语言", "控制其他 Mihomo 实例", "控制器地址", "访问密钥", "连接控制器"} {
				box, ok := v.Find(tr(key))
				if !ok || box.X < 0 || box.X+box.W > width || box.Y+box.H > 844 {
					t.Fatalf("%s at %.0f: %s not visible: %+v", code, width, key, box)
				}
			}
			var toggle, address, secret ui.Rect
			for _, node := range v.Access().Nodes {
				b := node.Bounds
				rect := ui.Rect{X: float32(b.X), Y: float32(b.Y), W: float32(b.W), H: float32(b.H)}
				switch {
				case node.Role == ui.RoleSwitch && node.Label == tr("连接控制器"):
					toggle = rect
				case node.Role == ui.RoleTextField && node.Label == tr("控制器地址"):
					address = rect
				case node.Role == ui.RoleTextField && node.Label == tr("访问密钥"):
					secret = rect
				}
			}
			if toggle.W == 0 || toggle.Y+toggle.H >= address.Y || address.Y+address.H >= secret.Y ||
				address.X != secret.X || address.W != secret.W || address.X+address.W > width-9 {
				t.Fatalf("%s at %.0f: toggle %+v, address %+v, key %+v", code, width, toggle, address, secret)
			}
			if width < 500 {
				title, _ := v.Find(tr("控制器地址"))
				if address.W < width-64 || address.Y < title.Y+title.H {
					t.Fatalf("%s at %.0f: expected a full row below %+v, got %+v", code, width, title, address)
				}
			} else if address.W != 300 {
				t.Fatalf("%s at %.0f: unexpected wide field %+v", code, width, address)
			}
			panelClick(t, v, tr("首页"))
			v.Advance(time.Second)
		}
	}
}

func TestPanelErrorFollowsLanguage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	l := newPanelLanguage("En", "")
	v := ui.NewTester(func() { pageWithLanguage("Web", server.URL, nil, l) }, 390, 844)
	defer v.Close()
	panelClick(t, v, "Connect to controller")
	awaitPanelText(t, v, "Controller returned HTTP 502")
	awaitPanelText(t, v, "Settings")
	awaitPanelText(t, v, "Connect to controller")
	if box, ok := v.Find("Controller returned HTTP 502"); !ok || box.Y < 740 {
		t.Fatalf("disconnected feedback not at bottom: %+v", box)
	}
	l.choice.Set("ZhHant")
	v.Advance(time.Second)
	awaitPanelText(t, v, "控制器傳回 HTTP 502")
	panelClick(t, v, "關閉")
	if _, ok := v.Find("控制器傳回 HTTP 502"); ok {
		t.Fatal("controller error still visible after dismissal")
	}
}

func TestWebLanguageSwitchKeepsSession(t *testing.T) {
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	l := newPanelLanguage("En", "System")
	v := ui.NewTester(func() { pageWithLanguage("Web", server.URL, nil, l) }, 390, 844)
	defer v.Close()
	awaitPanelText(t, v, "Connect to controller")
	l.choice.Set("Ja")
	v.Advance(time.Second)
	panelClick(t, v, locale.Text("Ja", "连接控制器"))
	awaitPanelText(t, v, locale.Text("Ja", "服务检测"))
	l.choice.Set("Ru")
	v.Advance(time.Second)
	panelClick(t, v, locale.Text("Ru", "首页"))
	v.Advance(time.Second)
	panelClick(t, v, locale.Text("Ru", "代理"))
	v.Advance(time.Second)
	awaitPanelText(t, v, locale.Text("Ru", "全部测速"))
	l.choice.Set("System")
	v.Advance(time.Second)
	awaitPanelText(t, v, locale.Text("En", "全部测速"))
	if reads.Load() != 1 {
		t.Fatalf("reconnected %d times", reads.Load())
	}
}
