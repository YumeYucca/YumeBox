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
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) homeDashboard(pal *palette, width func() float32) {
	ui.Column().Key("traffic").Style(s.MinWidth(0), s.Gap(homeSectionGap), s.Padding(homeSectionPadding, 0, 0, 0)).Children(func() {
		a.trafficStats(pal)
		dashboard.TrafficPlot(a.metrics, width, fontPx(12), a.tr("实时流量"), a.tr("暂无流量数据"))
	})
}

func (a *workspace) trafficStats(pal *palette) {
	number := homeMetricStyle(pal)
	reading := ui.ContentTransition{Numeric: true, Animation: navMotion}
	// Reserve the download rate's widest normal reading so upload stays put.
	rateWidth := ui.Current().ShapeText("1024.0 MiB/s", number, 0).Width
	homeSectionHeader().Style(s.Wrap(true)).Children(func() {
		for _, down := range []bool{true, false} {
			trafficReading(pal, down, func() string {
				total := "累计上传"
				m := a.metrics.Get()
				value := m.UploadTotal
				if down {
					total = "累计下载"
					value = m.DownloadTotal
				}
				return a.tr(total) + "  " + traffic.FormatBytes(value)
			}, func() {
				rate := ui.Text(func() string {
					m := a.metrics.Get()
					if down {
						return traffic.FormatBytes(m.Down) + "/s"
					}
					return traffic.FormatBytes(m.Up) + "/s"
				}).ContentTransition(reading).Style(number)
				if down {
					rate.Style(s.MinWidth(rateWidth))
				}
			})
		}
		today := ui.NewMemo(func() [2]int64 {
			history := a.metrics.Get().History
			if len(history) == 0 || history[0].Day != a.clock.Get().Format(time.DateOnly) {
				return [2]int64{}
			}
			return [2]int64{history[0].Down, history[0].Up}
		})
		ui.Text(func() string {
			v := today.Get()
			return a.tr("今日") + "  " + traffic.FormatBytes(v[0]+v[1])
		}).ContentTransition(reading).Style(homeSummaryStyle(pal), s.MarginLeft(s.AutoMargin)).Tooltip(func() string {
			v := today.Get()
			return a.tr("下载") + " " + traffic.FormatBytes(v[0]) + " · " + a.tr("上传") + " " + traffic.FormatBytes(v[1])
		})
	})
}

func trafficReading(pal *palette, down bool, hint func() string, content func()) ui.Element {
	icon, tone := "up", pal.textMuted
	if down {
		icon, tone = "down", pal.success
	}
	row := ui.Row().Style(s.Gap(4), s.Align(s.Center)).Tooltip(hint)
	row.Children(func() {
		symbol(icon, 18).Style(s.TextColor(tone), s.NoShrink(true))
		content()
	})
	return row
}
