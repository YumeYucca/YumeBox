// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) traffic(c *ui.Context, pal *palette) {
	spans := map[string]int{"今天": 1, "近 7 天": 7, "近 30 天": 30}
	refresh := func() {
		a.trafficLoaded = false
		if a.trafficDim == "日期" {
			return
		}
		source := "local"
		if a.remote.Get() {
			source = a.connected.Get()
		}
		daysCount := spans[a.trafficDays]
		gen := a.changed
		a.run("查询流量记录", func(ctx context.Context) (completion, error) {
			rows, err := a.db.Breakdown(source, daysCount)
			if err != nil {
				return nil, err
			}
			return func() {
				if gen == a.changed {
					a.trafficDetail, a.trafficLoaded = rows, true
				}
			}, nil
		})
	}
	ui.Row(c).AlignItems(ui.Stretch).Gap(12).Children(func() {
		for _, up := range []bool{false, true} {
			up := up
			sessionCard(c, pal, ui.Column(c)).Grow(1).Children(func() {
				title, arrow, color := "累计下载", "down", mint
				if up {
					title, arrow, color = "累计上传", "up", violet
				}
				ui.Row(c).TextColor(color).AlignItems(ui.Center).Children(func() {
					symbol(c, arrow, 18)
					ui.Text(c, a.tr(title)).FontWeight(600).FontSize(13)
					ui.Spacer(c)
					m := a.metrics.Get()
					rate := formatBytes(m.Down) + "/s"
					if up {
						rate = formatBytes(m.Up) + "/s"
					}
					ui.Text(c, rate).FontSize(13)
				})
				m := a.metrics.Get()
				total := formatBytes(m.DownloadTotal)
				if up {
					total = formatBytes(m.UploadTotal)
				}
				ui.Text(c, total).FontSize(26).FontWeight(700)
			})
		}
	})
	_, h := c.Size()
	if h >= 640 {
		sessionCard(c, pal, ui.Column(c)).Height(154).Gap(10).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				symbol(c, "activity", 17)
				ui.Text(c, a.tr("实时速率")).FontWeight(600).FontSize(13)
				ui.Spacer(c)
				ui.Text(c, a.tr("最近 45 次采样")).FontSize(13).TextColor(pal.textMuted)
			})
			a.rateChart(c, pal, true)
		})
	}
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, a.tr("流量记录")).FontSize(17).FontWeight(700).Grow(1)
		dim := popup(c, "traffic-dim", &a.trafficDim, []string{"日期", "进程", "节点"}, a.tr, 140, pal)
		if dim.Changed() {
			refresh()
		}
		days := popup(c, "traffic-days", &a.trafficDays, []string{"今天", "近 7 天", "近 30 天"}, a.tr, 150, pal)
		if days.Changed() {
			refresh()
		}
		refreshBtn := actionBtn(c, "traffic-refresh", a.tr("刷新"), pal)
		if a.busy.Get() {
			refreshBtn.Disabled(true)
		}
		if refreshBtn.Clicked() {
			refresh()
		}
	})
	ui.Scroll(c).Grow(1).MinHeight(0).Gap(10).Children(func() {
		if a.trafficDim != "日期" {
			found := false
			for _, item := range a.trafficDetail {
				if item.Kind != a.trafficDim {
					continue
				}
				found = true
				ui.Column(c).Padding(10, 12).Radius(10).Background(pal.chip).Children(func() {
					ui.Row(c).Gap(10).Children(func() {
						ui.Text(c, item.Name).FontSize(13).TextColor(pal.textMuted)
						ui.Text(c, "↑  "+formatBytes(item.Up)+"     ↓  "+formatBytes(item.Down)).FontSize(13).Grow(1).SingleLine()
					})
				})
			}
			if !found {
				a.emptyView(c, pal, "chart-column", a.tr("当前来源暂无归属记录"))
			}
			return
		}
		history := a.metrics.Get().History
		if len(history) == 0 {
			a.emptyView(c, pal, "chart-column", a.tr("当前来源暂无流量记录"))
			return
		}
		span := spans[a.trafficDays]
		start := time.Now().AddDate(0, 0, 1-span).Format(time.DateOnly)
		var peak int64 = 1
		for _, row := range history {
			if row.Day >= start {
				peak = max(peak, row.Up+row.Down)
			}
		}
		for _, row := range history {
			if row.Day < start {
				continue
			}
			ui.Column(c).Padding(10, 12).Radius(10).Background(pal.chip).Children(func() {
				ui.Row(c).Gap(10).Children(func() {
					ui.Text(c, row.Day).FontSize(13).TextColor(pal.textMuted)
					ui.Text(c, "↑  "+formatBytes(row.Up)+"     ↓  "+formatBytes(row.Down)).FontSize(13).Grow(1)
				})
				ui.Row(c).Height(7).Radius(4).Background(pal.chip).Clip().Children(func() {
					ui.Box(c).Height(7).Width(float32(max(1, 200*row.Down/peak))).Background(mint)
					ui.Box(c).Height(7).Width(float32(max(1, 200*row.Up/peak))).Background(violet)
				})
			})
		}
	})
}

func sessionCard(c *ui.Context, pal *palette, el ui.Element) ui.Element {
	el.Padding(14, 16).Gap(8).Radius(12).Background(pal.chip)
	return el
}

var _ = model.Breakdown{}
