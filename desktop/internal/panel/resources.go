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
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Resource struct {
	Key, Name, Detail, Vehicle, Value, Note string
	Warning                                 bool
}

func ProviderResource(st Style, p model.Provider) Resource {
	detail := VehicleLabel(st, p.VehicleType)
	count := len(p.Proxies)
	if p.Kind == providers.Rules {
		count = p.RuleCount
		detail = resourceDetail(detail, p.Behavior, strings.ToUpper(p.Format))
	}
	return Resource{
		Key: "provider-" + p.Kind + "-" + p.Name, Name: p.Name, Vehicle: p.VehicleType,
		Detail: detail, Value: strconv.Itoa(count), Note: DisplayTime(p.UpdatedAt),
	}
}

func resourceDetail(parts ...string) string {
	used := parts[:0]
	for _, part := range parts {
		if part != "" {
			used = append(used, part)
		}
	}
	return strings.Join(used, " · ")
}

func VehicleLabel(st Style, raw string) string {
	switch strings.ToLower(raw) {
	case "file":
		return st.Tr("本地文件")
	case "inline":
		return st.Tr("内联")
	case "http":
		return "HTTP"
	default:
		return raw
	}
}

func Updatable(p model.Provider) bool { return strings.EqualFold(p.VehicleType, "http") }

// ResourceCells fills the data columns of a row; callers provide actions and row styling.
func ResourceCells(st Style, item Resource, category string, wide bool) {
	name := s.Of(s.Grow(1.3), s.Basis(0), s.MinWidth(0))
	detail := s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
	cell := func(text string) ui.Element {
		if text == "" {
			text = "—"
		}
		return ui.Text(text).Style(s.MinWidth(0), s.Padding(0, 8), s.FontSize(st.Px(13)), s.FontFeatures("tnum"),
			s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
	}
	color := st.Text
	if item.Warning {
		color = st.Danger
	}
	if wide {
		cell(item.Name).Style(name)
		cell(category).Style(s.Width(st.Px(112)), s.NoShrink(true))
		cell(item.Detail).Style(detail)
		cell(item.Value).Style(s.Width(st.Px(112)), s.NoShrink(true), s.TextAlign(s.End), s.TextColor(color))
		cell(item.Note).Style(s.Width(st.Px(174)), s.NoShrink(true), s.TextAlign(s.End))
		return
	}
	secondary := s.Of(s.FontSize(st.Px(12)), s.TextColor(st.Muted))
	ui.Column().Style(name, s.Gap(2)).Children(func() {
		cell(item.Name)
		cell(resourceDetail(category, item.Detail)).Style(secondary)
	})
	ui.Column().Style(detail, s.Gap(2)).Children(func() {
		cell(item.Value).Style(s.TextAlign(s.End), s.TextColor(color))
		cell(item.Note).Style(secondary, s.TextAlign(s.End))
	})
}
