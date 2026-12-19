// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) traffic() {
	days := ui.NewSignal("近 7 天")
	dimension := ui.NewSignal("日期")
	detail := ui.NewSignal[*[]storage.Breakdown](nil)
	spans := map[string]int{"今天": 1, "近 7 天": 7, "近 30 天": 30}
	refresh := func() {
		detail.Set(nil)
		if dimension.Peek() == "日期" {
			return
		}
		source := "local"
		if a.remote.Peek() {
			source = a.connected.Peek()
		}
		daysCount := spans[days.Peek()]
		gen := a.changed
		a.run("查询流量记录", func(ctx context.Context) (completion, error) {
			rows, err := a.db.Breakdown(source, daysCount)
			if err != nil {
				return nil, err
			}
			return func() {
				if gen == a.changed {
					detail.Set(&rows)
				}
			}, nil
		})
	}
	ui.Row().Style(row, s.Align(s.Stretch)).Children(func() {
		for _, up := range []bool{false, true} {
			ui.Column().Style(card, stretch).Children(func() {
				title, arrow, color := "累计下载", "down", mint
				if up {
					title, arrow, color = "累计上传", "up", violet
				}
				ui.Row().Style(row, s.TextColor(color)).Children(func() {
					symbol(arrow, 18)
					ui.Text(a.tr(title)).Style(s.FontWeight(s.Semibold))
					ui.Spacer()
					ui.Text(func() string {
						m := a.metrics.Get()
						if up {
							return formatBytes(m.Up) + "/s"
						}
						return formatBytes(m.Down) + "/s"
					}).Style(s.FontSize(13))
				})
				ui.Text(func() string {
					m := a.metrics.Get()
					if up {
						return formatBytes(m.UploadTotal)
					}
					return formatBytes(m.DownloadTotal)
				}).Style(heading)
			})
		}
	})
	ui.Show(func() bool { return a.window.Size().Get().Height >= 640 }, func() {
		ui.Column().Style(card, s.Gap(10), s.Height(154)).Children(func() {
			ui.Row().Style(row).Children(func() {
				symbol("activity", 17)
				ui.Text(a.tr("实时速率")).Style(s.FontWeight(s.Semibold))
				ui.Spacer()
				ui.Text(a.tr("最近 45 次采样")).Style(muted)
			})
			a.rateChart(true)
		})
	})
	ui.Row().Style(row).Children(func() {
		ui.Text(a.tr("流量记录")).Style(sectionTitle, stretch)
		ui.SelectNamed(dimension, []string{"日期", "进程", "节点"}, a.tr).OnChange(refresh).Style(selectStyle).Disabled(a.busy)
		ui.SelectNamed(days, []string{"今天", "近 7 天", "近 30 天"}, a.tr).OnChange(refresh).Style(selectStyle).Disabled(a.busy)
		action(a.tr("刷新"), refresh).Disabled(a.busy)
	})
	ui.ScrollView().Style(stretch, s.Gap(10)).Children(func() {
		ui.Dynamic(func() {
			if kind := dimension.Get(); kind != "日期" {
				list := detail.Get()
				found := false
				if list != nil {
					for _, item := range *list {
						if item.Kind != kind {
							continue
						}
						found = true
						line(item.Name, "↑  "+formatBytes(item.Up)+"     ↓  "+formatBytes(item.Down))
					}
				}
				if !found {
					a.emptyView("chart-column", a.tr("当前来源暂无归属记录"))
				}
				return
			}
			history := a.metrics.Get().History
			if len(history) == 0 {
				a.emptyView("chart-column", a.tr("当前来源暂无流量记录"))
				return
			}
			span := spans[days.Get()]
			start := time.Now().AddDate(0, 0, 1-span).Format(time.DateOnly)
			var peak int64 = 1
			for _, h := range history {
				if h.Day >= start {
					peak = max(peak, h.Up+h.Down)
				}
			}
			for _, h := range history {
				if h.Day < start {
					continue
				}
				ui.Column().Style(card, s.Padding(12)).Children(func() {
					line(h.Day, "↑  "+formatBytes(h.Up)+"     ↓  "+formatBytes(h.Down))
					ui.Row().Style(s.Height(7), s.Radius(4), s.Background(wash), s.Overflow(s.Clip)).Children(func() {
						ui.Box().Style(s.Height(7), s.Width(s.Percent(float32(h.Down)*100/float32(peak))), s.Background(mint))
						ui.Box().Style(s.Height(7), s.Width(s.Percent(float32(h.Up)*100/float32(peak))), s.Background(violet))
					})
				})
			}
		})
	})
}
