// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/proxy"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) measure(names []proxy.Member) {
	client := a.client
	if client == nil || len(names) == 0 {
		return
	}
	a.run("测速", func(ctx context.Context) (completion, error) {
		results, err := proxy.Measure(ctx, names, client.Probe, func(count, total int) {
			a.update(func() {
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

func (a *workspace) proxies(c *ui.Context, pal *palette) {
	state := a.data.Get()
	if state == nil {
		ui.Column(c).Grow(1).MinHeight(0).Center().Gap(12).Children(func() {
			ui.Box(c).Size(44, 44).Radius(12).Background(pal.chip).TextColor(pal.textMuted).Center().Children(func() {
				ui.Icon(c, symbols["plane-takeoff"]).Size(22, 22)
			})
			if a.library.Peek().Active == "" {
				ui.Text(c, a.tr("导入第一份配置")).FontSize(15).FontWeight(650).TextColor(pal.text)
				start := primaryBtn(c, "proxy-import", a.tr("导入配置"), pal).Disabled(a.busy.Get())
				if start.Clicked() {
					a.toggle()
				}
			} else {
				ui.Text(c, a.tr("节点预览")).FontSize(15).FontWeight(650).TextColor(pal.text)
				start := primaryBtn(c, "proxy-preview", a.tr("打开预览"), pal).Disabled(a.busy.Get())
				if start.Clicked() {
					a.start(true)
				}
			}
		})
		return
	}
	winW, _ := c.Size()
	wide := winW >= 980
	ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
		if !wide && len(state.Groups) > 0 {
			popup(c, "proxy-group-mobile", a.group.Ptr(), state.Groups, func(v string) string { return v }, 180, pal)
		}
		textField(c, "proxy-search", a.search.Ptr(), a.tr("搜索节点"), 200, pal)
		popup(c, "proxy-order", a.order.Ptr(), []string{"原始顺序", "按延迟", "按名称"}, a.tr, 130, pal)
		popup(c, "proxy-layout", a.layout.Ptr(), []string{"卡片", "列表"}, a.tr, 100, pal)
		refresh := roundAction(c, pal, "proxy-refresh", "redo-dot", a.tr("刷新")).Disabled(a.busy.Get())
		if refresh.Clicked() {
			a.operation("刷新", nil)
		}
	})
	if len(state.Groups) == 0 {
		ui.Text(c, a.tr("当前配置没有代理组")).FontSize(13).TextColor(pal.textMuted)
		return
	}
	ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Gap(14).Children(func() {
		if wide {
			ui.Scroll(c.Key("proxy-groups")).Width(190).Shrink(0).Padding(8).Gap(4).Radius(12).Background(pal.chip).Children(func() {
				ui.Text(c, a.tr("代理组")).FontSize(12).TextColor(pal.textMuted).Padding(6, 4)
				for _, name := range state.Groups {
					name := name
					group := state.Proxies[name]
					sel := name == a.group.Get()
					row := ui.Row(c.Key("group-"+name)).Height(rowH).Padding(0, 8).Gap(8).AlignItems(ui.Center).Radius(7).FillWidth()
					if sel {
						row.Background(pal.rowSelected)
						chosen(row, pal)
					} else if row.Hovered() {
						row.Background(pal.rowHover)
					}
					if row.Clicked() && !sel {
						a.group.Set(name)
					}
					row.Children(func() {
						icn := symbols["rocket"]
						if strings.EqualFold(group.Type, "Selector") {
							icn = symbols["zap"]
						}
						ic := ui.Icon(c, icn).Size(15, 15).TextColor(pal.textMuted)
						if sel {
							ic.TextColor(pal.accent)
						}
						ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
							ui.Text(c, name).FontSize(12.5).FontWeight(550).TextColor(pal.text).SingleLine().Ellipsis("…")
							ui.Text(c, fmt.Sprintf("%s · %d", group.Type, len(group.All))).FontSize(11).TextColor(pal.textFaint).SingleLine()
						})
					})
				}
			})
		}
		ui.Scroll(c.Key("proxy-nodes")).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			ui.Column(c).Gap(12).Children(func() {
				a.groupNodes(c, pal, state, a.group.Get())
			})
		})
	})
}

func (a *workspace) groupNodes(c *ui.Context, pal *palette, state *proxy.Snapshot, name string) {
	group := state.Proxies[name]
	writable := strings.EqualFold(group.Type, "Selector") && !a.local.Peek().Preview
	ui.Row(c).Padding(10, 12).Radius(12).Background(pal.chip).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Box(c).Size(36, 36).Radius(10).TextColor(pal.accent).Background(pal.accent.Alpha(.12)).Center().Children(func() {
			symbol(c, "plane-takeoff", 18)
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, group.Now).FontSize(14).FontWeight(650).TextColor(pal.text).SingleLine().Ellipsis("…")
			caption := fmt.Sprintf("%s  ·  %s  ·  %d %s", name, group.Type, len(group.All), a.tr("节点"))
			if !writable {
				caption += "  ·  " + a.tr("只读")
			}
			ui.Text(c, caption).FontSize(12).TextColor(pal.textMuted).SingleLine().Ellipsis("…")
		})
		measure := actionBtn(c, "measure-group", a.tr("本组测速"), pal).Disabled(a.busy.Get())
		if measure.Clicked() {
			a.measure(group.All)
		}
		all := actionBtn(c, "measure-all", a.tr("全部测速"), pal).Disabled(a.busy.Get())
		if all.Clicked() {
			var names []proxy.Member
			for _, key := range state.Groups {
				names = append(names, state.Proxies[key].All...)
			}
			a.measure(names)
		}
	})
	nodes := state.Members(name, a.query.Get(), a.order.Get())
	if len(nodes) == 0 {
		ui.Text(c, a.tr("没有符合条件的节点")).FontSize(13).TextColor(pal.textMuted)
		return
	}
	if a.layout.Get() == "列表" {
		ui.Column(c).Gap(6).Children(func() {
			for _, n := range nodes {
				a.nodeCard(c, pal, name, n, state.Proxies[string(n)], group.Now == string(n), writable, 0)
			}
		})
		return
	}
	ui.Row(c).Wrap().Gap(10).AlignItems(ui.Stretch).Children(func() {
		for _, n := range nodes {
			a.nodeCard(c, pal, name, n, state.Proxies[string(n)], group.Now == string(n), writable, 190)
		}
	})
}

func (a *workspace) nodeCard(c *ui.Context, pal *palette, group string, n proxy.Member, p proxy.Node, active, writable bool, width float32) {
	node := string(n)
	tile := ui.Column(c).Padding(11, 12).Gap(6).Radius(12).Background(pal.chip)
	if width > 0 {
		tile.Width(width)
	}
	if active {
		tile.Border(1, pal.accent.Alpha(.45)).Background(pal.card)
		chosen(tile, pal)
	}
	tile.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, node).FontSize(13).FontWeight(600).TextColor(pal.text).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			if active {
				ui.Icon(c, checkIcon).Size(14, 14).TextColor(pal.accent)
			}
		})
		ui.Text(c, p.Type).FontSize(11.5).TextColor(pal.textMuted).SingleLine().Ellipsis("…")
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			label := a.tr("测速")
			color := pal.textMuted
			if d := p.Delay(); d > 0 {
				label = fmt.Sprintf("%d ms", d)
				color = pal.accent
				if d > 250 {
					color = pal.attention
				}
			} else if len(p.History) > 0 {
				label = a.tr("超时")
				color = pal.danger
			}
			measure := roundAction(c, pal, "measure-"+group+"-"+node, "zap", a.tr("测速")).Disabled(a.busy.Get())
			if measure.Clicked() {
				a.measure([]proxy.Member{n})
			}
			ui.Text(c, label).FontSize(12).TextColor(color).SingleLine()
			ui.Spacer(c)
			if writable && !active {
				sw := actionBtn(c, "switch-"+group+"-"+node, a.tr("切换"), pal).Disabled(a.busy.Get())
				if sw.Clicked() {
					a.switchNode(group, node)
				}
			}
		})
	})
}

func (a *workspace) switchNode(group, node string) {
	a.operation("切换节点", func(ctx context.Context, c *controller.Client) error { return c.SelectProxy(ctx, group, node) })
}
