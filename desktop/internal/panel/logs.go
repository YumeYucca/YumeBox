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

package panel

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keep the newest entries even if the controller outpaces the UI.
const logLimit = 300

type LogBuffer struct {
	mu          sync.Mutex
	entries     [logLimit]model.LogEntry
	next, count int
}

func (b *LogBuffer) Add(entry model.LogEntry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries[b.next] = entry
	b.next = (b.next + 1) % logLimit
	b.count = min(b.count+1, logLimit)
}

// Drain never modifies a previously published snapshot.
func (b *LogBuffer) Drain(previous []model.LogEntry) []model.LogEntry {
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

type LogRow struct {
	Time                   time.Time
	Source, Level, Message string
	Ordinal                int
}

func LogRows(core []model.LogEntry, events []LogRow, label, level, query string) []LogRow {
	query = strings.ToLower(strings.TrimSpace(query))
	rows := make([]LogRow, 0, len(core)+len(events))
	add := func(item LogRow) {
		switch item.Level {
		case "warn":
			item.Level = "warning"
		case "panic", "fatal":
			item.Level = "error"
		}
		if level != "全部" && level != item.Level {
			return
		}
		if query != "" && !strings.Contains(strings.ToLower(item.Source+" "+item.Level+" "+item.Message), query) {
			return
		}
		rows = append(rows, item)
	}
	for _, entry := range core {
		add(LogRow{Time: entry.Time, Source: label, Level: entry.Level, Message: entry.Message})
	}
	for _, event := range events {
		add(event)
	}
	slices.Reverse(rows)
	slices.SortStableFunc(rows, func(a, b LogRow) int { return b.Time.Compare(a.Time) })
	for i := 1; i < len(rows); i++ {
		if rows[i].Time == rows[i-1].Time {
			rows[i].Ordinal = rows[i-1].Ordinal + 1
		}
	}
	return rows
}

func LogCard(st Style, item LogRow, decorate func(ui.Element)) {
	color := st.Muted
	switch item.Level {
	case "info":
		color = st.Info
	case "warning":
		color = st.Warning
	case "error":
		color = st.Danger
	}
	card := ui.Column().Selectable().Style(s.MinWidth(0), s.Gap(8), s.Padding(14, 16), s.Radius(16))
	decorate(card)
	card.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.MinWidth(0)).Children(func() {
			ui.Text(strings.ToUpper(item.Level)).Style(s.FontSize(st.Px(11)), s.FontWeight(650), s.TextColor(color), s.Background(color.Alpha(.1)), s.Radius(6), s.Padding(3, 7), s.MaxWidth(st.Px(86)), s.SingleLine(true), s.Ellipsis("…"))
			ui.Text(item.Source).Style(s.FontSize(st.Px(12)), s.TextColor(st.Muted), s.MinWidth(0), s.Grow(1), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			ui.Text(item.Time.Format("15:04:05.000")).Style(s.FontSize(st.Px(12)), s.TextColor(st.Muted), s.FontFeatures("tnum"), s.NoShrink(true)).Tooltip(item.Time.Format("2006-01-02 15:04:05.000"))
		})
		ui.Text(item.Message).Style(s.FontSize(st.Px(13.5)), s.TextColor(st.Text), s.LineHeight(1.4), s.BreakAll(true), s.MinWidth(0))
	})
}
