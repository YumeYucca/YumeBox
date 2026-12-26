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
	"slices"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *session) logsPage() {
	ctx := a.pageContext()
	buffer := new(panel.LogBuffer)
	problem := ui.NewSignal("")
	var cancel context.CancelFunc
	start := func() {
		if cancel != nil {
			cancel()
		}
		stream, stop := context.WithCancel(ctx)
		cancel = stop
		problem.Set("")
		a.run(stream, func(ctx context.Context) error {
			return a.client.StreamLogs(ctx, "debug", buffer.Add)
		}, func(err error) {
			if err != nil {
				problem.Set(err.Error())
			}
		})
	}
	start()
	ui.Show(func() bool { return problem.Get() != "" }, func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(problem).Style(s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0))
			ui.Button("重试").OnClick(start)
		})
	})
	logList(buffer)
}

func logList(buffer *panel.LogBuffer) {
	view := ui.Current()
	paused := ui.NewSignal(false)
	entries := ui.NewSignalFunc([]model.LogEntry(nil), slices.Equal)
	// The ring bounds pending data even while the displayed slice is frozen.
	merge := func() { entries.Set(buffer.Drain(entries.Peek())) }
	var stop func()
	var tick func()
	tick = func() {
		if !paused.Peek() {
			merge()
		}
		stop = view.After(time.Second, tick)
	}
	tick()
	ui.OnCleanup(func() { stop() })
	query, level := ui.NewSignal(""), ui.NewSignal("全部")
	scroll := ui.NewScrollState()
	ui.Watch(query.Get, func(_, _ string) { scroll.ScrollTo(0, 0) })
	ui.Watch(level.Get, func(_, _ string) { scroll.ScrollTo(0, 0) })
	ui.Row().Style(row).Children(func() {
		ui.TextInput(query).Label("搜索日志").Placeholder("搜索日志").Style(s.MinWidth(140), s.Grow(1))
		ui.Select(level, func() []string { return []string{"全部", "debug", "info", "warning", "error"} }).Label("日志级别").Style(s.Width(118))
		ui.Show(paused, func() {
			ui.Button("恢复").OnClick(func() { merge(); paused.Set(false) })
		}, func() { ui.Button("暂停").OnClick(func() { paused.Set(true) }) })
		ui.Button("清空").OnClick(func() { buffer.Drain(nil); entries.Set(nil); paused.Set(false) })
	})
	rows := ui.NewMemoFunc(func() []panel.LogRow {
		return panel.LogRows(entries.Get(), nil, "内核日志", level.Get(), query.Get())
	}, slices.Equal)
	ui.Show(func() bool { return len(rows.Get()) == 0 }, func() { ui.Text("暂无内核日志").Style(muted) }, func() {
		list := ui.List(rows, func(item panel.LogRow) panel.LogRow { return item }, func(item panel.LogRow, _ ui.ListRow) {
			panel.LogCard(browserStyle, item, func(el ui.Element) { el.Style(card) })
		})
		list.Style(body, s.Gap(8)).KeepOffset(func() bool { return scroll.Y() < 1 }).EstimatedRowHeight(90).RowLabel(func(item panel.LogRow) string { return item.Level + " " + item.Message })
		list.Element.TrackScroll(scroll)
	})
}
