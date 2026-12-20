// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) traffic(pal *palette) {
	c := ui.Current()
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
	ui.Row().Style(s.Align(s.Stretch), s.Gap(12)).Children(func() {
		for _, up := range []bool{false, true} {
			up := up
			sessionCard(pal, ui.Column()).Style(s.Grow(1)).Children(func() {
				title, arrow, color := "累计下载", "down", mint
				if up {
					title, arrow, color = "累计上传", "up", violet
				}
				ui.Row().Style(s.TextColor(color), s.Align(s.Center)).Children(func() {
					symbol(arrow, 18)
					ui.Text(a.tr(title)).Style(s.FontWeight(600), s.FontSize(fontPx(13)))
					ui.Spacer()
					m := a.metrics.Get()
					rate := formatBytes(m.Down) + "/s"
					if up {
						rate = formatBytes(m.Up) + "/s"
					}
					ui.Text(rate).Style(s.FontSize(fontPx(13)))
				})
				m := a.metrics.Get()
				total := formatBytes(m.DownloadTotal)
				if up {
					total = formatBytes(m.UploadTotal)
				}
				ui.Text(total).Style(s.FontSize(fontPx(26)), s.FontWeight(700))
			})
		}
	})
	h := c.Size().Get().Height
	if h >= 640 {
		sessionCard(pal, ui.Column()).Style(s.Height(154), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				symbol("activity", 17)
				ui.Text(a.tr("实时速率")).Style(s.FontWeight(600), s.FontSize(fontPx(13)))
				ui.Spacer()
				ui.Text(a.tr("最近 45 次采样")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
			})
			a.rateChart(pal, true)
		})
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(a.tr("流量记录")).Style(s.FontSize(fontPx(17)), s.FontWeight(700), s.Grow(1))
		popup("traffic-dim", &a.trafficDim, []string{"日期", "进程", "节点"}, a.tr, 140, pal)
		popup("traffic-days", &a.trafficDays, []string{"今天", "近 7 天", "近 30 天"}, a.tr, 150, pal)
		_ = refresh
		refreshBtn := actionBtn("traffic-refresh", a.tr("刷新"), pal).Disabled(a.busy)
		refreshBtn.OnClick(func() {
			refresh()
		})
	})
	history := a.metrics.Get().History
	if a.trafficDim != "日期" {
		found := false
		for _, item := range a.trafficDetail {
			if item.Kind == a.trafficDim {
				found = true
				break
			}
		}
		if !found {
			a.emptyStateFill(pal, pal.card, "traffic-breakdown", emptySceneSearch, a.tr("当前来源暂无归属记录"), "", nil)
			return
		}
	} else if len(history) == 0 {
		a.emptyStateFill(pal, pal.card, "traffic-history", emptySceneInbox, a.tr("当前来源暂无流量记录"), "", nil)
		return
	}
	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Gap(10)).Children(func() {
		if a.trafficDim != "日期" {
			for _, item := range a.trafficDetail {
				if item.Kind != a.trafficDim {
					continue
				}
				ui.Column().Style(s.Padding(10, 12), s.Radius(10), s.Background(pal.chip)).Children(func() {
					ui.Row().Style(s.Gap(10)).Children(func() {
						ui.Text(item.Name).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
						ui.Text("↑  "+formatBytes(item.Up)+"     ↓  "+formatBytes(item.Down)).Style(s.FontSize(fontPx(13)), s.Grow(1), s.SingleLine(true))
					})
				})
			}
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
			ui.Column().Style(s.Padding(10, 12), s.Radius(10), s.Background(pal.chip)).Children(func() {
				ui.Row().Style(s.Gap(10)).Children(func() {
					ui.Text(row.Day).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
					ui.Text("↑  "+formatBytes(row.Up)+"     ↓  "+formatBytes(row.Down)).Style(s.FontSize(fontPx(13)), s.Grow(1))
				})
				ui.Row().Style(s.Height(7), s.Radius(4), s.Background(pal.chip), s.Overflow(s.Clip)).Children(func() {
					ui.Box().Style(s.Height(7), s.Width(float32(max(1, 200*row.Down/peak))), s.Background(mint))
					ui.Box().Style(s.Height(7), s.Width(float32(max(1, 200*row.Up/peak))), s.Background(violet))
				})
			})
		}
	})
}

func sessionCard(pal *palette, el ui.Element) ui.Element {
	return el.Style(s.Padding(14, 16), s.Gap(8), s.Radius(12), s.Background(pal.chip))
}

var _ = model.Breakdown{}
