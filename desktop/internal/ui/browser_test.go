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
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestPausedLogList(t *testing.T) {
	var b panel.LogBuffer
	add := func(msg string) { b.Add(model.LogEntry{Level: "info", Message: msg}) }
	add("before")
	a := &workspace{cfg: NewSignal(model.Defaults()), monitor: newMonitor(model.Defaults()), session: newSession("", "")}
	a.pendingLogs = &b
	a.logsSource.Set(1)
	a.drainLogs()
	v := ui.NewTester(func() {
		a.monitorToolbar(paletteFor(), "日志", ui.NewSignal(dashboardLayout{tools: 1100}))
		a.logsPage(paletteFor(), 1)
	}, 1200, 844)
	defer v.Close()
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	visible := func(label string, want bool) {
		t.Helper()
		if _, ok := v.Find(label); ok != want {
			t.Fatalf("%q visible=%t, texts: %v", label, ok, v.Texts())
		}
	}
	click("暂停")
	add("during")
	a.drainLogs()
	v.Advance(2 * time.Second)
	visible("before", true)
	visible("during", false)
	click("继续")
	visible("during", true)
	click("暂停")
	add("pending")
	click("清空")
	a.drainLogs()
	v.Advance(time.Second)
	visible("本次会话暂无相关事件", true)
	visible("pending", false)
	visible("暂停", true)
	add("<strong>plain</strong>")
	a.drainLogs()
	v.Advance(time.Second)
	visible("<strong>plain</strong>", true)
}
