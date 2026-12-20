// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/proxy"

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

func (a *workspace) proxies(pal *palette) {
	c := ui.Current()
	state := a.data.Get()
	if state == nil {
		if a.library.Peek().Active == "" {
			a.emptyStateFill(pal, pal.card, "proxy-empty", emptySceneInbox, a.tr("导入第一份配置"), "", func() ui.Element {
				start := primaryBtn("proxy-import", a.tr("导入配置"), pal).Disabled(a.busy)
				start.OnClick(func() {
					a.toggle()
				})
				return start
			})
		} else {
			a.emptyStateFill(pal, pal.card, "proxy-preview", emptySceneInbox, a.tr("节点预览"), "", func() ui.Element {
				start := primaryBtn("proxy-preview", a.tr("打开预览"), pal).Disabled(a.busy)
				start.OnClick(func() {
					a.start(true)
				})
				return start
			})
		}
		return
	}
	winW := c.Size().Get().Width
	wide := winW >= 980
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
		if !wide && len(state.Groups) > 0 {
			popup("proxy-group-mobile", a.group, state.Groups, func(v string) string { return v }, 180, pal)
		}
		textField("proxy-search", a.search, a.tr("搜索节点"), 200, pal)
		popup("proxy-order", a.order, []string{"原始顺序", "按延迟", "按名称"}, a.tr, 130, pal)
		popup("proxy-layout", a.layout, []string{"卡片", "列表"}, a.tr, 100, pal)
		refresh := roundAction(pal, "proxy-refresh", "redo-dot", a.tr("刷新")).Disabled(a.busy)
		refresh.OnClick(func() {
			a.operation("刷新", nil)
		})
	})
	if len(state.Groups) == 0 {
		a.emptyStateFill(pal, pal.card, "proxy-groups", emptySceneInbox, a.tr("当前配置没有代理组"), "", nil)
		return
	}
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Gap(14)).Children(func() {
		if wide {
			ui.ScrollView().Key("proxy-groups").Style(s.Width(190), s.NoShrink(true), s.Padding(8), s.Gap(4), s.Radius(12), s.Background(pal.chip)).Children(func() {
				ui.Text(a.tr("代理组")).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.Padding(6, 4))
				for _, name := range state.Groups {
					name := name
					group := state.Proxies[name]
					sel := name == a.group.Get()
					row := ui.Row().Key("group-"+name).Style(s.Height(rowH), s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Radius(7), s.Width(s.Fill), s.Hover(s.Background(pal.rowHover)))
					if sel {
						row.Style(s.Background(pal.rowSelected))
						chosen(row, pal)
					} else {
						row.OnClick(func() { a.group.Set(name) })
					}
					row.Children(func() {
						icn := symbols["rocket"]
						if strings.EqualFold(group.Type, "Selector") {
							icn = symbols["zap"]
						}
						iconColor := pal.textMuted
						if sel {
							iconColor = pal.accent
						}
						ui.Icon(icn).Style(s.Width(15), s.Height(15), s.TextColor(iconColor))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
							ui.Text(name).Style(s.FontSize(fontPx(12.5)), s.FontWeight(550), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…"))
							ui.Textf("%s · %d", group.Type, len(group.All)).Style(s.FontSize(fontPx(11)), s.TextColor(pal.textFaint), s.SingleLine(true))
						})
					})
				}
			})
		}
		ui.ScrollView().Key("proxy-nodes").Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				a.groupNodes(pal, state, a.group.Get())
			})
		})
	})
}

func (a *workspace) groupNodes(pal *palette, state *proxy.Snapshot, name string) {
	group := state.Proxies[name]
	writable := strings.EqualFold(group.Type, "Selector") && !a.local.Peek().Preview
	ui.Row().Style(s.Padding(10, 12), s.Radius(12), s.Background(pal.chip), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Box().Style(s.Width(36), s.Height(36), s.Radius(10), s.TextColor(pal.accent), s.Background(pal.accent.Alpha(.12)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			symbol("plane-takeoff", 18)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(group.Now).Style(s.FontSize(fontPx(14)), s.FontWeight(650), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…"))
			caption := fmt.Sprintf("%s  ·  %s  ·  %d %s", name, group.Type, len(group.All), a.tr("节点"))
			if !writable {
				caption += "  ·  " + a.tr("只读")
			}
			ui.Text(caption).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…"))
		})
		measure := actionBtn("measure-group", a.tr("本组测速"), pal).Disabled(a.busy)
		measure.OnClick(func() {
			a.measure(group.All)
		})
		all := actionBtn("measure-all", a.tr("全部测速"), pal).Disabled(a.busy)
		all.OnClick(func() {
			var names []proxy.Member
			for _, key := range state.Groups {
				names = append(names, state.Proxies[key].All...)
			}
			a.measure(names)
		})
	})
	nodes := state.Members(name, a.query.Get(), a.order.Get())
	if len(nodes) == 0 {
		scene := emptySceneInbox
		if a.query.Get() != "" {
			scene = emptySceneSearch
		}
		ui.Box().Style(s.Padding(16, 0)).Children(func() {
			a.emptyState(pal, pal.chip, "proxy-nodes-"+name, scene, a.tr("没有符合条件的节点"), "", nil)
		})
		return
	}
	if a.layout.Get() == "列表" {
		ui.Column().Style(s.Gap(6)).Children(func() {
			for _, n := range nodes {
				a.nodeCard(pal, name, n, state.Proxies[string(n)], group.Now == string(n), writable, 0)
			}
		})
		return
	}
	ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		for _, n := range nodes {
			a.nodeCard(pal, name, n, state.Proxies[string(n)], group.Now == string(n), writable, 190)
		}
	})
}

func (a *workspace) nodeCard(pal *palette, group string, n proxy.Member, p proxy.Node, active, writable bool, width float32) {
	node := string(n)
	tile := ui.Column().Style(s.Padding(11, 12), s.Gap(6), s.Radius(12), s.Background(pal.chip))
	if width > 0 {
		tile.Style(s.Width(width))
	}
	if active {
		tile.Style(s.BorderWidth(1), s.BorderColor(pal.accent.Alpha(.45)), s.Background(pal.card))
		chosen(tile, pal)
	}
	tile.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(node).Style(s.FontSize(fontPx(13)), s.FontWeight(600), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0))
			if active {
				ui.Icon(checkIcon).Style(s.Width(14), s.Height(14), s.TextColor(pal.accent))
			}
		})
		ui.Text(p.Type).Style(s.FontSize(fontPx(11.5)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…"))
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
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
			measure := roundAction(pal, "measure-"+group+"-"+node, "zap", a.tr("测速")).Disabled(a.busy)
			measure.OnClick(func() {
				a.measure([]proxy.Member{n})
			})
			ui.Text(label).Style(s.FontSize(fontPx(12)), s.TextColor(color), s.SingleLine(true))
			ui.Spacer()
			if writable && !active {
				sw := actionBtn("switch-"+group+"-"+node, a.tr("切换"), pal).Disabled(a.busy)
				sw.OnClick(func() {
					a.switchNode(group, node)
				})
			}
		})
	})
}

func (a *workspace) switchNode(group, node string) {
	a.operation("切换节点", func(ctx context.Context, c *controller.Client) error { return c.SelectProxy(ctx, group, node) })
}
