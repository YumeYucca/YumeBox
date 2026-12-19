// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/controller"
	"github.com/YumeYucca/YumeBox-Desktop/internal/proxy"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) measure(names []proxy.Member) {
	client := a.client
	if client == nil || len(names) == 0 {
		return
	}
	a.run("测速", func(ctx context.Context) (completion, error) {
		results, err := proxy.Measure(ctx, names, client.Probe, func(count, total int) {
			a.window.Post(func() {
				if ctx.Err() == nil {
					a.task.Set(fmt.Sprintf("测速 %d / %d", count, total))
				}
			})
		})
		if err != nil {
			return nil, err
		}
		snapshot, err := client.Read(ctx)
		if err != nil {
			return nil, err
		}
		for n, ms := range results {
			p := snapshot.Proxies[string(n)]
			p.History = []struct{ Delay int }{{ms}}
			snapshot.Proxies[string(n)] = p
		}
		return func() {
			if client == a.client {
				a.publish(snapshot)
			}
		}, nil
	})
}

func (a *workspace) proxies() {
	ui.DynamicOn(a.data.Get, func(state *proxy.Snapshot) {
		if state == nil {
			ui.Column().Style(card, s.Align(s.Center), s.Padding(38), s.Gap(16)).Children(func() {
				ui.Icon(symbols["plane-takeoff"]).Style(s.Width(48), s.Height(48), s.TextColor(accent))
				if a.library.Peek().Active == "" {
					ui.Text(a.tr("导入第一份配置")).Style(sectionTitle)
					primary(a.tr("导入配置"), a.toggle).Disabled(a.busy)
				} else {
					ui.Text(a.tr("节点预览")).Style(sectionTitle)
					primary(a.tr("打开预览"), func() { a.start(true) }).Disabled(a.busy)
				}
			})
			return
		}
		wide := a.window.Size().Peek().Width >= 1100 && !a.collapsed.Peek()
		ui.Row().Style(row).Children(func() {
			if !wide && len(state.Groups) > 0 {
				ui.Select(a.group, state.Groups).Label(a.tr("代理组")).Style(stretch, s.Height(40)).Disabled(a.busy)
			}
			ui.Row().Style(row, stretch, s.Height(42), s.Padding(0, 14), s.Radius(14), s.Background(sheet)).Children(func() {
				symbol("search", 17)
				ui.TextInput(a.query).Placeholder(a.tr("搜索节点")).Label(a.tr("搜索节点")).Style(stretch, s.Height(36), s.BorderWidth(0), s.Background(s.Transparent))
			})
			ui.SelectNamed(a.order, []string{"原始顺序", "按延迟", "按名称"}, a.tr).Style(selectStyle, s.Width(125))
			ui.SelectNamed(a.layout, []string{"卡片", "列表"}, a.tr).Style(selectStyle, s.Width(105))
			roundAction("redo-dot", a.tr("刷新"), func() { a.operation("刷新", nil) }).Disabled(a.busy)
		})
		if len(state.Groups) == 0 {
			ui.Text(a.tr("当前配置没有代理组")).Style(muted)
			return
		}
		ui.Row().Style(stretch, s.MinHeight(0), s.Align(s.Stretch), s.Gap(18)).Children(func() {
			if wide {
				ui.ScrollView().Style(s.Width(195), s.Padding(10), s.Gap(6), s.Radius(18), s.Background(sheet.Alpha(.9)), softShadow).Children(func() {
					ui.Text(a.tr("代理组")).Style(muted, s.Margin(10))
					for _, name := range state.Groups {
						group := state.Proxies[name]
						ui.Button("").Label(name).Style(touch, s.Padding(12), s.Height(68), s.Radius(17), s.Gap(9), s.BorderWidth(0), s.Dynamic(func() s.Attr {
							if name == a.group.Get() {
								return s.Of(s.Background(accent.Alpha(.14)), s.TextColor(accent))
							}
							return s.Of(s.Background(s.Transparent), s.TextColor(ink), s.Hover(s.Background(wash)))
						})).OnClick(func() { a.group.Set(name) }).Children(func() {
							icon := "zap"
							if strings.EqualFold(group.Type, "Selector") {
								icon = "rocket"
							}
							symbol(icon, 18)
							ui.Column().Style(stretch, s.Gap(5)).Children(func() {
								ui.Text(name).Style(s.SingleLine(true), s.FontWeight(s.Bold))
								ui.Text(fmt.Sprintf("%s  ·  %d", group.Type, len(group.All))).Style(muted, s.SingleLine(true))
							})
						})
					}
				})
			}
			ui.Column().Style(stretch, s.Gap(16)).Children(func() {
				ui.DynamicOn(a.group.Get, func(name string) { a.groupNodes(state, name) })
			})
		})
	})
}

func (a *workspace) groupNodes(state *proxy.Snapshot, name string) {
	group := state.Proxies[name]
	writable := strings.EqualFold(group.Type, "Selector") && !a.local.Peek().Preview
	ui.Row().Style(row, s.Padding(12, 15), s.Background(sheet.Alpha(.91)), s.Radius(18), pageIn).Children(func() {
		ui.Box().Style(s.Width(38), s.Height(38), s.Radius(13), s.TextColor(ocean), s.Background(ocean.Alpha(.12)), s.Align(s.Center), s.Justify(s.Center)).Children(func() { symbol("plane-takeoff", 19) })
		ui.Column().Style(stretch, s.Gap(5)).Children(func() {
			ui.Text(group.Now).Style(sectionTitle, s.SingleLine(true))
			caption := fmt.Sprintf("%s  ·  %s  ·  %d %s", name, group.Type, len(group.All), a.tr("节点"))
			if !writable {
				caption += "  ·  " + a.tr("只读")
			}
			ui.Text(caption).Style(muted, s.SingleLine(true))
		})
		action(a.tr("本组测速"), func() { a.measure(group.All) }).Disabled(a.busy)
		primary(a.tr("全部测速"), func() {
			var all []proxy.Member
			for _, key := range state.Groups {
				all = append(all, state.Proxies[key].All...)
			}
			a.measure(all)
		}).Disabled(a.busy)
	})
	nodes := ui.NewMemoFunc(func() []proxy.Member {
		return state.Members(name, a.query.Get(), a.order.Get())
	}, nil)

	ui.Show(func() bool { return len(nodes.Get()) == 0 }, func() { ui.Text(a.tr("没有符合条件的节点")).Style(muted) })
	ui.DynamicOn(a.layout.Get, func(layout string) {
		width := float32(195)
		if layout == "列表" {
			width = 10000
		}
		ui.GridView(nodes, func(n proxy.Member) proxy.Member { return n }, func(n proxy.Member, _ ui.ListRow) {
			a.nodeCard(name, n, state.Proxies[string(n)], group.Now == string(n), writable)
		}).CellSize(width, 104).Style(stretch, s.Gap(12))
	})
}

func (a *workspace) nodeCard(group string, n proxy.Member, p proxy.Node, active, writable bool) {
	node := string(n)
	tile := ui.Box().Style(fill, s.Radius(18), s.Overflow(s.Clip), s.Background(sheet), s.BorderWidth(1), s.BorderColor(edge))
	if active {
		tile.Style(s.BorderColor(accent.Alpha(.5)), s.Background(panel))
	}
	tile.Children(func() {
		body := func() {
			ui.Column().Style(fill, s.Padding(15), s.Gap(12)).Children(func() {
				ui.Row().Style(row).Children(func() {
					ui.Text(node).Style(stretch, s.FontSize(15), s.FontWeight(s.Bold), s.SingleLine(true))
					if active {
						ui.Icon(symbols["circle-check-big"]).Style(s.Width(18), s.Height(18), s.TextColor(accent))
					}
				})
				ui.Text(p.Type).Style(muted, s.SingleLine(true), s.Margin(0, 65, 0, 0))
			})
		}
		if writable && !active {
			ui.Button("").Label(a.tr("切换到")+" "+node).Tooltip(node).Style(fill, touch, s.Padding(0), s.Background(s.Transparent), s.TextColor(ink), s.BorderWidth(0), s.Hover(s.Background(accent.Alpha(.08)))).Disabled(a.busy).OnClick(func() { a.switchNode(group, node) }).Children(body)
		} else {
			body()
		}
		label := a.tr("测速")
		color := ocean
		if d := p.Delay(); d > 0 {
			label = fmt.Sprintf("%d ms", d)
			color = mint
			if d > 250 {
				color = s.LightDark(s.Hex("#a36507"), s.Hex("#ffcb74"))
			}
		} else if len(p.History) > 0 {
			label = a.tr("超时")
			color = s.Hex("#cf5366")
		}
		action(label, func() { a.measure([]proxy.Member{n}) }).Style(s.Position(s.Absolute), s.Right(12), s.Bottom(11), s.Height(28), s.Padding(0, 9), s.FontSize(13), s.TextColor(color), s.Background(color.Alpha(.1))).Disabled(a.busy)
	})
}

func (a *workspace) switchNode(group, node string) {
	a.operation("切换节点", func(ctx context.Context, c *controller.Client) error { return c.SelectProxy(ctx, group, node) })
}
