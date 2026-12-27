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
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDesktopAboutNavigation(t *testing.T) {
	a := &workspace{cfg: NewSignal(model.Settings{Language: "Zh"}), page: NewSignal("首页")}
	var target string
	v := ui.NewTester(func() {
		nav := dashboard.Navigator{
			Page: a.page, Tr: a.tr, Hint: a.tr, Profiles: true, Toolbar: func() {},
			Navigate: func(page string) { target = page },
		}
		nav.Header(dashboard.Colors(false), a.dashboardLayout(), true)
	}, 650, 550)
	defer v.Close()
	if err := v.Click("首页"); err != nil {
		t.Fatal(err)
	}
	v.MoveTo(ui.Point{X: 4, Y: 300})
	v.Advance(time.Second)
	settings, found := v.Find("设置")
	about, ok := v.Find("关于")
	if !found || !ok || about.X < settings.X+settings.W || about.X+about.W > 650-controlsRoom() {
		t.Fatalf("settings %+v, about %+v", settings, about)
	}
	if err := v.Click("关于"); err != nil || target != "关于" || pageID(target) != "about" {
		t.Fatalf("About action targeted %q: %v", target, err)
	}
}

func TestDesktopLogNavigation(t *testing.T) {
	cfg := model.Settings{Language: "Zh", LogLevel: "全部", EventFilter: "全部"}
	a := &workspace{session: newSession("", ""), monitor: newMonitor(cfg), cfg: NewSignal(cfg), page: NewSignal("日志")}
	stamp := time.Unix(100, 0)
	a.coreLogs.Set([]model.LogEntry{{Time: stamp, Level: "warn", Message: "kernel line"}})
	a.events.Set([]model.Event{{Time: stamp, Kind: "异常", Message: "session event"}})
	v := ui.NewTester(func() {
		pal := paletteFor()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			a.tabBar(pal, "日志", logTabs, a.logsSource, tabEqual)
			d := Dashboard{native: a}
			pageBody(pageMaxWidth, a.dashboardLocation, d.dashboardBackward, func(loc dashboardLocation) { a.logsPage(pal, loc.tab) })
		})
	}, 800, 480)
	defer v.Close()
	for _, tc := range []struct{ tab, show, hide, level string }{{"内核日志", "kernel line", "session event", "WARNING"}, {"会话事件", "session event", "kernel line", "ERROR"}} {
		if err := v.Click(tc.tab); err != nil {
			t.Fatal(err)
		}
		v.Advance(time.Second)
		if box, ok := v.Find(tc.show); !ok || box.H <= 0 || box.Y < 0 || box.Y+box.H > 480 {
			t.Fatalf("%s: %v not in view: %v", tc.tab, box, v.Texts())
		}
		if _, ok := v.Find(tc.level); !ok {
			t.Fatalf("%s: level missing", tc.tab)
		}
		if _, ok := v.Find(tc.hide); ok {
			t.Fatalf("unrelated source shown on %s", tc.tab)
		}
	}
}
