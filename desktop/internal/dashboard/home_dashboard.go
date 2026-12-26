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

package dashboard

import (
	"runtime"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *Home) homeDashboard(pal *Palette, width func() float32) {
	ui.Column().Key("traffic").Style(s.MinWidth(0), s.Gap(homeSectionGap), s.Padding(homeSectionPadding, 0, 0, 0)).Children(func() {
		a.trafficStats(pal)
		plot := func() {
			TrafficPlot(a.Metrics, width, fontPx(12), a.Tr("实时流量"), a.Tr("暂无流量数据"))
		}
		if runtime.GOOS == "js" {
			// Keep the dot grid off the WASM draw path between samples. Cache
			// its parent so the grid's own hover and data repaints invalidate it.
			ui.Box().Style(s.Width(s.Fill)).Cache().Children(plot)
		} else {
			plot()
		}
	})
}

func (a *Home) trafficStats(pal *Palette) {
	number := homeMetricStyle(pal)
	reading := ui.ContentTransition{Numeric: true, Animation: navMotion}
	// Reserve the download rate's widest normal reading so upload stays put.
	rateWidth := ui.Current().ShapeText("1024.0 MiB/s", number, 0).Width
	homeSectionHeader().Style(s.Wrap(true)).Children(func() {
		for _, down := range []bool{true, false} {
			style := number
			if down {
				style = s.Of(number, s.MinWidth(rateWidth))
			}
			panel.TrafficReading(panel.Style{Px: fontPx, Tr: a.Tr, Success: pal.Success, Muted: pal.TextMuted}, a.Metrics, down, style, func() { trafficArrow(pal, down) }, false)
		}
		today := ui.NewMemo(func() [2]int64 {
			m := a.Metrics.Get()
			if a.Clock == nil {
				return [2]int64{m.DownloadTotal, m.UploadTotal}
			}
			history := m.History
			if len(history) == 0 || history[0].Day != a.Clock().Format(time.DateOnly) {
				return [2]int64{}
			}
			return [2]int64{history[0].Down, history[0].Up}
		})
		ui.Text(func() string {
			v := today.Get()
			label := "今日"
			if a.Clock == nil {
				label = "累计"
			}
			return a.Tr(label) + "  " + traffic.FormatBytes(v[0]+v[1])
		}).ContentTransition(reading).Style(homeSummaryStyle(pal), s.MarginLeft(s.AutoMargin)).Tooltip(func() string {
			v := today.Get()
			return a.Tr("下载") + " " + traffic.FormatBytes(v[0]) + " · " + a.Tr("上传") + " " + traffic.FormatBytes(v[1])
		})
	})
}

func trafficArrow(pal *Palette, down bool) {
	icon, tone := "up", pal.TextMuted
	if down {
		icon, tone = "down", pal.Success
	}
	Symbol(icon, 18).Style(s.TextColor(tone), s.NoShrink(true))
}
