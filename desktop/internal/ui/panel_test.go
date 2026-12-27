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

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
			pageBody(pageMaxWidth, a.dashboardLocation, dashboardBackward, func(loc dashboardLocation) { a.logsPage(pal, loc.tab) })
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
