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
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var trafficTransition = ui.ContentTransition{Numeric: true, Animation: ui.Animation{Duration: 135 * time.Millisecond, Ease: ui.EaseOut}}

// TrafficReading shows one direction's rate and either an inline total or a tooltip.
func TrafficReading(st Style, m ui.Reader[*traffic.Metrics], down bool, number s.Attr, icon func(), inlineTotal bool) {
	direction, tone, totalLabel := "↑", st.Muted, "累计上传"
	if down {
		direction, tone, totalLabel = "↓", st.Success, "累计下载"
	}
	totalLabel = st.Tr(totalLabel) + "  "
	total := func() string {
		v := m.Get()
		if down {
			return totalLabel + traffic.FormatBytes(v.DownloadTotal)
		}
		return totalLabel + traffic.FormatBytes(v.UploadTotal)
	}
	rate := func() {
		reading := ui.Row().Style(s.Gap(4), s.Align(s.Center))
		if !inlineTotal {
			reading.Tooltip(total)
		}
		reading.Children(func() {
			if icon != nil {
				icon()
			} else {
				ui.Text(direction).Style(s.TextColor(tone), s.NoShrink(true))
			}
			ui.Text(func() string {
				v := m.Get()
				if down {
					return traffic.FormatBytes(v.Down) + "/s"
				}
				return traffic.FormatBytes(v.Up) + "/s"
			}).Style(number).ContentTransition(trafficTransition)
		})
	}
	if !inlineTotal {
		rate()
		return
	}
	ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
		rate()
		ui.Text(total).Style(s.FontSize(st.Px(13)), s.TextColor(st.Muted))
	})
}
