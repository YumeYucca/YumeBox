// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) startLogs(ctx context.Context, c *controller.Client) {
	buffer := &logBuffer{}
	a.pendingLogs = buffer
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		for ctx.Err() == nil {
			_ = c.StreamLogs(ctx, "debug", buffer.add)
			if ctx.Err() != nil {
				return
			}
			timer := time.NewTimer(1500 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}()
}

// Keep the newest entries even if the controller produces logs faster than
// the window can paint. A new stream owns a separate buffer.
const logLimit = 300

type logBuffer struct {
	mu          sync.Mutex
	entries     [logLimit]model.LogEntry
	next, count int
}

func (b *logBuffer) add(entry model.LogEntry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries[b.next] = entry
	b.next = (b.next + 1) % logLimit
	b.count = min(b.count+1, logLimit)
}
func (b *logBuffer) drain(previous []model.LogEntry) []model.LogEntry {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.count == 0 {
		return previous
	}
	previous = previous[max(0, len(previous)+b.count-logLimit):]
	out := make([]model.LogEntry, len(previous), len(previous)+b.count)
	copy(out, previous)
	for i := b.count; i > 0; i-- {
		index := (b.next + logLimit - i) % logLimit
		out = append(out, b.entries[index])
		b.entries[index] = model.LogEntry{}
	}
	b.count = 0
	return out
}

type logSnapshot struct {
	core   []model.LogEntry
	events []engine.Event
}

func (a *workspace) logData() logSnapshot {
	if snap := a.logsFrozen.Get(); snap != nil {
		return *snap
	}
	return logSnapshot{a.coreLogs.Get(), a.events.Get()}
}

var logTabs = []navigationItem{{title: "全部", icon: "list"}, {title: "内核日志", icon: "cpu"}, {title: "会话事件", icon: "clipboard-clock"}}

func logFilterWidth() float32 { return max(116, fontPx(126)) }

func (a *workspace) logFilters(pal *palette, wide bool) {
	source := a.logsSource.Get()
	filter := a.logsLevel
	options := []string{"全部", "debug", "info", "warning", "error"}
	label := func(v string) string {
		if v == "全部" {
			return a.tr("全部级别")
		}
		return strings.ToUpper(v)
	}
	if source == 2 {
		filter, options, label = a.logsFilter, []string{"全部", "内核", "配置", "异常"}, a.tr
	}

	// Only offer the action that applies to this source. In a narrow window
	// it shares the filter menu, never the search field's popover.
	var key, icon, title string
	var run func()
	var disabled func() bool
	switch source {
	case 1:
		key, icon, title = "core-clear", "delete", a.tr("清空")
		disabled = func() bool { return len(a.logData().core) == 0 }
		run = func() {
			if a.pendingLogs != nil {
				a.pendingLogs.drain(nil)
			}
			a.coreLogs.Set(nil)
			a.logsFrozen.Set(nil)
		}
	case 2:
		key, icon, title = "event-export", "up", a.tr("导出日志")
		disabled = a.blocked(dialogTask)
		run = func() { a.exportEvents(a.logRows(source)) }
	}
	if wide {
		width := logFilterWidth()
		filterKey := "core-level"
		if source == 2 {
			filterKey = "event-filter"
		}
		popup(filterKey, filter, options, label, width, pal).Style(
			s.Width(width), s.Height(toolbarH), s.Padding(0, 5, 0, 12), s.Radius(16), s.Justify(s.SpaceBetween), s.NoShrink(true), s.Background(pal.chip),
		)
		if run != nil {
			toolbarAction(pal, key, icon, title).Disabled(disabled).OnClick(run)
		}
		return
	}
	trigger := toolbarAction(pal, "log-options", "settings-2", a.tr("显示选项"))
	trigger.Tooltip(func() string { return a.tr("显示选项") + " · " + label(filter.Get()) })
	trigger.Style(s.Dynamic(func() s.Attr {
		if filter.Get() != "全部" {
			return s.Of(s.Background(pal.rowSelected), s.TextColor(pal.accent))
		}
		return s.Background(pal.chip)
	}))
	actionMenu(trigger, pal, s.End, max(190, logFilterWidth()), func(m *ui.MenuParts) {
		for _, option := range options {
			menuRow(m.RadioItem(filter, option), label(option), filter.Peek() == option, pal)
		}
		if run != nil {
			workspaceRule(pal)
			menuRow(m.Item().Key(key).Disabled(disabled).OnClick(run), title, false, pal)
		}
	})
}

func (a *workspace) pauseLogs(pal *palette) {
	a.pauseButton(pal, a.logsFrozen.Get() != nil, func() {
		if a.logsFrozen.Peek() != nil {
			a.logsFrozen.Set(nil)
			return
		}
		data := a.logData()
		a.logsFrozen.Set(&data)
	})
}

type logRow struct {
	time                   time.Time
	source, level, message string
	// Identical lines can arrive in the same clock tick.
	ordinal int
}

func (a *workspace) logRows(source int) []logRow {
	snapshot := a.logData()
	level, kind := a.logsLevel.Get(), a.logsFilter.Get()
	query := strings.TrimSpace(a.logsQuery.Get())
	rows := make([]logRow, 0, len(snapshot.core)+len(snapshot.events))
	add := func(t time.Time, tag, severity, text string) {
		if source != 2 && level != "全部" && level != severity {
			return
		}
		if query != "" && !containsFold(tag+" "+severity+" "+text, query) {
			return
		}
		rows = append(rows, logRow{time: t, source: tag, level: severity, message: text})
	}
	if source != 2 {
		label := a.tr("内核日志")
		for _, v := range snapshot.core {
			severity := v.Level
			switch severity {
			case "warn":
				severity = "warning"
			case "fatal", "panic":
				severity = "error"
			}
			add(v.Time, label, severity, v.Message)
		}
	}
	if source != 1 {
		for _, v := range snapshot.events {
			if source == 2 && kind != "全部" && kind != v.Kind {
				continue
			}
			severity := "info"
			if v.Kind == "异常" {
				severity = "error"
			}
			add(v.Time, a.tr("会话事件")+" · "+a.tr(v.Kind), severity, v.Message)
		}
	}
	slices.Reverse(rows)
	slices.SortStableFunc(rows, func(a, b logRow) int { return b.time.Compare(a.time) })
	for i := 1; i < len(rows); i++ {
		if rows[i].time == rows[i-1].time {
			rows[i].ordinal = rows[i-1].ordinal + 1
		}
	}
	return rows
}

func (a *workspace) logsPage(pal *palette, source int) {
	rows := ui.NewMemoFunc(func() []logRow { return a.logRows(source) }, slices.Equal)
	selected := ui.NewSignal(logRow{})
	scroll := ui.NewScrollState()
	type filters struct {
		kind, level, query string
	}
	ui.Watch(func() filters {
		return filters{a.logsFilter.Get(), a.logsLevel.Get(), a.logsQuery.Get()}
	}, func(_, _ filters) {
		selected.Set(logRow{})
		scroll.ScrollTo(0, 0)
	})
	a.withInspector(pal, "日志详情", func() bool { return selected.Get() != (logRow{}) && slices.Contains(rows.Get(), selected.Get()) }, func() { selected.Set(logRow{}) }, func() {
		ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
			a.emptyStateFill(pal, pal.card, "logs-empty", emptySceneInbox, a.tr("本次会话暂无相关事件"), "", nil)
		})
		ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
			scrollViewport(scroll, func() ui.Element {
				list := ui.List(rows, func(item logRow) logRow { return item }, func(item logRow, r ui.ListRow) { logCard(pal, item, r) })
				list.Style(s.Padding(pageInset), s.Gap(workspaceCardGap)).
					Select(selected).SelectionColor(s.Transparent).SelectionTextColor(pal.text).
					KeepOffset(func() bool { return scroll.Y() < 1 }).
					EstimatedRowHeight(36 + fontPx(40)).
					RowLabel(func(item logRow) string { return item.level + " " + item.message })
				return list.Element.Key("log-list")
			})
		})
	}, func() {
		ui.Dynamic(func() {
			entry := selected.Get()
			if entry == (logRow{}) {
				return
			}
			a.detail(pal, "时间", entry.time.Format("2006-01-02 15:04:05.000"))
			a.detail(pal, "来源", entry.source)
			a.detail(pal, "日志级别", strings.ToUpper(entry.level))
			a.detail(pal, "消息", entry.message)
		})
	})
}

func logCard(pal *palette, item logRow, r ui.ListRow) {
	color := pal.textMuted
	switch item.level {
	case "info":
		color = hx(0x0665C9)
		if pal.dark {
			color = hx(0x69B2FF)
		}
	case "warning":
		color = pal.attention
	case "error":
		color = pal.danger
	}
	ui.Column().Style(s.MinWidth(0), s.Gap(8), s.Padding(14, 16), s.Radius(listCardRadius)).MaterialFunc(func() ui.Material {
		if r.Selected() {
			return cardSurface{selection: pal}
		}
		return cardSurface{fill: pal.chip, hover: pal.chip.Mix(pal.text, .025)}
	}).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.MinWidth(0)).Children(func() {
			ui.Text(strings.ToUpper(item.level)).Style(
				s.FontSize(fontPx(11)), s.FontWeight(650), s.TextColor(color), s.Radius(6), s.Padding(3, 7), s.NoShrink(true),
			).Material(cardSurface{fill: color.Alpha(.11)})
			ui.Text(item.source).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.MinWidth(0),
				s.Grow(1), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			ui.Text(item.time.Format("15:04:05.000")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted),
				s.FontFeatures("tnum"), s.NoShrink(true)).Tooltip(item.time.Format(time.DateTime))
		})
		ui.Text(item.message).Style(s.FontSize(fontPx(13.5)), s.TextColor(pal.text), s.LineHeight(1.4), s.BreakAll(true), s.MinWidth(0))
	})
}

func (a *workspace) exportEvents(list []logRow) {
	title := a.tr("导出本次会话事件")
	a.run(dialogTask, "导出日志", func(ctx context.Context) (completion, error) {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: title, DefaultPath: "YumeBox.log"})
		if err != nil || path == "" {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !strings.HasSuffix(path, ".log") {
			path += ".log"
		}
		f, err := os.CreateTemp(filepath.Dir(path), ".yumebox-log-*")
		if err != nil {
			return nil, err
		}
		defer os.Remove(f.Name())
		defer f.Close()
		for _, item := range slices.Backward(list) {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if _, err = fmt.Fprintln(f, item.time.Format(time.DateTime), item.source, item.level, item.message); err != nil {
				return nil, err
			}
		}
		if err = f.Close(); err != nil {
			return nil, err
		}
		if err = os.Rename(f.Name(), path); err != nil {
			return nil, err
		}
		return func() { a.notice.Set("日志已导出") }, nil
	})
}
