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
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/search"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type RuleRow struct {
	Number                int
	Kind, Content, Target string
	Updated               string
	Count                 int
	Hits, Misses          uint64
	Rule                  *controller.Rule
	enabled               *ui.Signal[bool]
	Provider              *model.Provider
}

func RuleRows(rules []controller.Rule) []*RuleRow {
	// Store the rows together. The sorted and filtered views only move
	// pointers, preserving the controller's original index and switch state.
	items := make([]RuleRow, len(rules))
	rows := make([]*RuleRow, len(rules))
	for i := range rules {
		r := &rules[i]
		row := &items[i]
		*row = RuleRow{Number: i + 1, Kind: r.Type, Content: r.Payload, Target: r.Proxy, Rule: r, Count: r.Size}
		if row.Content == "" {
			row.Content = r.Type
		}
		if extra := r.Extra; extra != nil {
			row.Hits, row.Misses = extra.HitCount, extra.MissCount
		}
		rows[i] = row
	}
	return rows
}

func RuleSetRows(st Style, list []model.Provider) []*RuleRow {
	rows := make([]*RuleRow, len(list))
	for i := range list {
		p := &list[i]
		rows[i] = &RuleRow{Number: i + 1, Kind: p.Behavior, Content: p.Name, Target: VehicleLabel(st, p.VehicleType), Count: p.RuleCount, Updated: DisplayTime(p.UpdatedAt), Provider: p}
	}
	return rows
}

type RuleColumn int

const (
	RuleNumber RuleColumn = iota
	RuleKind
	RuleContent
	RuleTarget
	RuleCount
	RuleHits
	RuleUpdated
)

type RuleField struct {
	Column           RuleColumn
	Label            string
	Weight, MinWidth float32
}

func (f RuleField) Numeric() bool {
	return f.Column == RuleNumber || f.Column == RuleCount || f.Column == RuleHits
}

func (f RuleField) Width(st Style) s.Attr {
	if f.Column == RuleNumber {
		return s.Of(s.Width(max(66, st.Px(62)+10)), s.NoShrink(true))
	}
	return s.Of(s.Basis(0), s.Grow(f.Weight))
}

func RuleFields(all []*RuleRow, sets bool) []RuleField {
	if sets {
		return []RuleField{
			{RuleNumber, "#", 0, 0},
			{RuleContent, "名称", 2.1, 0},
			{RuleCount, "规则数量", 1, 0},
			{RuleKind, "行为", 1, 400},
			{RuleTarget, "来源", 1, 520},
			{RuleUpdated, "更新时间", 1.8, 730},
		}
	}
	fields := []RuleField{
		{RuleNumber, "#", 0, 0},
		{RuleKind, "类型", 1.3, 420},
		{RuleContent, "内容", 2.35, 0},
		{RuleTarget, "策略", 1.35, 0},
	}
	if slices.ContainsFunc(all, func(r *RuleRow) bool { return r.Count > 0 }) {
		fields = append(fields, RuleField{RuleCount, "规则数量", 1.05, 815})
	}
	if slices.ContainsFunc(all, func(r *RuleRow) bool { return r.Rule.Extra != nil }) {
		fields = append(fields, RuleField{RuleHits, "命中 / 未命中", 1.45, 610})
	}
	return fields
}

func (row *RuleRow) Value(column RuleColumn) string {
	switch column {
	case RuleNumber:
		return strconv.Itoa(row.Number)
	case RuleKind:
		return row.Kind
	case RuleContent:
		return row.Content
	case RuleTarget:
		return row.Target
	case RuleHits:
		if row.Rule != nil && row.Rule.Extra != nil {
			return strconv.FormatUint(row.Hits, 10) + " / " + strconv.FormatUint(row.Misses, 10)
		}
	case RuleUpdated:
		return row.Updated
	case RuleCount:
		if row.Count > 0 || row.Provider != nil {
			return strconv.Itoa(row.Count)
		}
	}
	return ""
}

type RuleOrder struct {
	Column RuleColumn
	Desc   bool
}

func (order RuleOrder) compare(left, right *RuleRow) int {
	if order.Desc {
		left, right = right, left
	}
	switch order.Column {
	case RuleNumber:
		return cmp.Compare(left.Number, right.Number)
	case RuleCount:
		return cmp.Compare(left.Count, right.Count)
	case RuleHits:
		return cmp.Or(cmp.Compare(left.Hits, right.Hits), cmp.Compare(left.Misses, right.Misses))
	}
	return strings.Compare(left.Value(order.Column), right.Value(order.Column))
}

func FilterRules(all []*RuleRow, query string, order RuleOrder) []*RuleRow {
	match := search.New(query)
	if match.Empty() && order == (RuleOrder{}) {
		return all
	}
	var filtered []*RuleRow
	if match.Empty() {
		filtered = slices.Clone(all)
	} else {
		for _, row := range all {
			if !match.Fields(row.Kind, row.Content, row.Target) {
				continue
			}
			if filtered == nil {
				filtered = make([]*RuleRow, 0, min(64, len(all)))
			}
			filtered = append(filtered, row)
		}
	}
	if order != (RuleOrder{}) {
		slices.SortStableFunc(filtered, order.compare)
	}
	return filtered
}

// Only materialized rows need a live binding between the list and the switch.
func (row *RuleRow) EnabledSignal() *ui.Signal[bool] {
	if row.enabled == nil {
		row.enabled = ui.NewSignal(row.Rule == nil || row.Rule.Extra == nil || !row.Rule.Extra.Disabled)
	}
	return row.enabled
}

func (row *RuleRow) Cells(st Style, fields []RuleField, pause func()) {
	disabled := row.Rule != nil && row.Rule.Extra != nil && !row.EnabledSignal().Get()
	for _, f := range fields {
		text := row.Value(f.Column)
		if text == "" {
			text = "—"
		}
		fg, align := st.Text, s.Start
		if disabled || f.Column == RuleNumber {
			fg = st.Muted
		}
		if f.Numeric() {
			align = s.End
		}
		cell := s.Of(s.MinWidth(0), s.FontSize(st.Px(13)), s.TextColor(fg), s.TextAlign(align), s.SingleLine(true), s.Ellipsis("…"), s.FontFeatures("tnum"))
		if f.Column == RuleNumber && disabled {
			ui.Row().Style(f.Width(st), s.Padding(0, 8, 0, 5), s.Gap(3), s.Align(s.Center)).Children(func() {
				pause()
				ui.Text(text).Style(s.Grow(1), cell).TooltipTruncated()
			})
			continue
		}
		ui.Text(text).Style(f.Width(st), s.Padding(0, 8), cell).TooltipTruncated()
	}
}
