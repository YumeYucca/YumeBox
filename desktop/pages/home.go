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
	"fmt"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *session) dashboard() {
	ui.Row().Style(row).Children(func() {
		ui.Text(a.client.Endpoint()).Style(muted, s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		ui.Button("刷新").Disabled(a.busy).OnClick(func() { a.refresh(nil) })
	})
	trafficCard := ui.Column().Style(card)
	size := trafficCard.Size()
	trafficCard.Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("实时流量").Style(heading)
			ui.Text(func() string {
				m := a.metrics.Get()
				if m.Sampled.IsZero() {
					return ""
				}
				return fmt.Sprintf("%d 个活动连接", len(m.Connections))
			}).Style(muted, s.MarginLeft(s.AutoMargin))
		})
		ui.Show(func() bool { return a.pollError.Get() != "" }, func() {
			ui.Text(a.pollError).Style(s.TextColor(s.Palette.Warning))
		})
		ui.Row().Style(row).Children(func() {
			for _, down := range [...]bool{true, false} {
				panel.TrafficReading(browserStyle, a.metrics, down, heading, nil, true)
			}
		})
		dashboard.TrafficPlot(a.metrics, func() float32 { return max(1, size.Get().Width-38) }, 12, "实时流量", "暂无流量数据")
	})
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("运行模式").Style(heading, s.Grow(1))
			for _, mode := range [...]struct{ key, label string }{{"rule", "规则"}, {"global", "全局"}, {"direct", "直连"}} {
				selected := func() bool { return strings.EqualFold(a.data.Get().Mode, mode.key) }
				ui.Show(selected, func() {
					ui.PrimaryButton(mode.label).Disabled(true)
				}, func() {
					ui.Button(mode.label).Disabled(a.busy).OnClick(func() {
						a.refresh(func(ctx context.Context) error { return a.client.SetMode(ctx, mode.key) })
					})
				})
			}
		})
	})
}
