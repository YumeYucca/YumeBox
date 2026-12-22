// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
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
	progress := a.tr("测速 %d / %d")
	a.run("测速", func(ctx context.Context) (completion, error) {
		results, err := proxy.Measure(ctx, names, client.Probe, func(count, total int) {
			a.update(func() {
				if ctx.Err() == nil {
					a.task.Set(fmt.Sprintf(progress, count, total))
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

func (a *workspace) proxies(pal *palette, width func() float32) {
	body := ui.Row().Key("proxy-browser").Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Align(s.Stretch))
	compact := ui.NewMemo(func() bool { return width() < fontPx(660) })
	groupWidth := func() float32 { return min(fontPx(315), max(fontPx(234), width()*.297)) }
	// Snapshot refreshes rebuild the visible cards. Retain the viewport unless
	// the user changes which set of nodes they are browsing.
	groupScroll, nodeScroll := ui.NewScrollState(), ui.NewScrollState()
	ui.Watch(a.search.Get, func(_, _ string) { groupScroll.ScrollTo(0, 0) })
	ui.Effect(func() {
		_ = a.search.Get()
		_ = a.group.Get()
		_ = a.order.Get()
		_ = a.layout.Get()
		nodeScroll.ScrollTo(0, 0)
	})
	body.Children(func() {
		ui.Dynamic(func() {
			state := a.data.Get()
			if state == nil || len(state.Groups) == 0 {
				a.proxyEmpty(pal, state == nil)
				return
			}
			term := strings.TrimSpace(a.search.Get())
			groups := state.Groups
			if term != "" {
				groups = nil
				for _, name := range state.Groups {
					if containsFold(name, term) || slices.ContainsFunc(state.Proxies[name].All, func(m proxy.Member) bool { return containsFold(string(m), term) }) {
						groups = append(groups, name)
					}
				}
			}
			if len(groups) == 0 {
				a.emptyStateFill(pal, pal.card, "proxy-search", emptySceneSearch, a.tr("没有匹配的节点"), "", func() ui.Element {
					return actionBtn("clear-node-search", a.tr("清空搜索"), pal).OnClick(func() { a.search.Set("") })
				})
				return
			}
			selected := ui.NewMemo(func() string {
				if name := a.group.Get(); slices.Contains(groups, name) {
					return name
				}
				return groups[0]
			})
			narrow := compact.Get()
			if !narrow {
				ui.Column().Key("proxy-groups").Style(s.Width(groupWidth), s.MinHeight(0), s.NoShrink(true)).Children(func() {
					ui.Row().Style(s.Height(max(66, fontPx(54))), s.NoShrink(true), s.Padding(0, pageInset), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text(a.tr("代理组")).Style(s.FontSize(fontPx(17)), s.FontWeight(600), s.TextColor(pal.text))
						ui.Text(strconv.Itoa(len(groups))).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
					})
					a.groupList(pal, state, groups, selected, nil, groupScroll)
				})
			}
			ui.Column().Key("proxy-nodes").Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0)).Children(func() {
				ui.Dynamic(func() {
					name := selected.Get()
					a.nodeHeader(pal, state, name, groups, selected, narrow)
					query := term
					if containsFold(name, term) {
						query = ""
					}
					nodes := state.Members(name, query, a.order.Get())
					if len(nodes) == 0 {
						a.emptyStateFill(pal, pal.card, "group-empty", emptySceneInbox, a.tr("暂无节点"), "", nil)
						return
					}
					a.nodeGrid(pal, state, name, nodes, nodeScroll, func() float32 {
						w := width()
						if !narrow {
							w -= groupWidth()
						}
						return w
					})
				})
			})
		})
	})
}

func (a *workspace) proxyEmpty(pal *palette, offline bool) {
	scene, title, detail := emptySceneOffline, "启动内核后查看代理组和节点", ""
	var action func() ui.Element
	switch {
	case !offline:
		scene, title = emptySceneInbox, "当前配置没有代理组"
	case a.busy.Get():
		title = "正在加载"
	case a.client != nil:
		title = "节点刷新失败，请重试"
		action = func() ui.Element {
			return actionBtn("proxy-retry", a.tr("重试"), pal).OnClick(func() { a.operation("刷新", nil) })
		}
	case a.local.Get().Phase == engine.Failed:
		title = "启动失败"
	case a.library.Get().Active == "":
		scene, title, detail = emptySceneInbox, "导入第一份配置", a.tr("拖入 YAML 文件，或添加订阅链接。")
	}
	a.emptyStateFill(pal, pal.card, "proxy-empty", scene, a.tr(title), detail, action)
}

func (a *workspace) groupList(pal *palette, state *proxy.Snapshot, groups []string, selected ui.Reader[string], open *Signal[bool], scroll *ui.ScrollState) {
	items := ui.NewSignalFunc(groups, slices.Equal)
	height := max(64, fontPx(54))
	inset := float32(8)
	if open != nil {
		inset = 0
	}
	list := ui.List(items, func(name string) string { return name }, func(name string, _ ui.ListRow) {
		group := state.Proxies[name]
		ui.Box().Style(s.Height(height), s.Width(s.Fill), s.Padding(2, inset)).Children(func() {
			ui.ButtonBase().Key("proxy-group-"+name).Label(name).Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(12), s.Align(s.Center), s.Gap(10), s.Padding(0, 12), s.Dynamic(func() s.Attr {
				if selected.Get() == name {
					return s.Background(pal.rowSelectedInactive)
				}
				return s.Hover(s.Background(pal.rowHover))
			})).Children(func() {
				groupGlyph(pal, name, group.Type)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Text(extractFlaggedName(name).name).Style(s.FontSize(fontPx(14.5)), s.FontWeight(600), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
					route := extractFlaggedName(group.Now).name
					if route == "" {
						route = nodeTypeDisplayName(group.Type)
					}
					ui.Text(route).Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				})
				ui.Text(strconv.Itoa(len(group.All))).Style(s.NoShrink(true), s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.FontFeatures("tnum"))
			}).OnClick(func() {
				a.group.Set(name)
				if open != nil {
					open.Set(false)
				}
			})
		})
	})
	list.RowHeight(height).RowLabel(func(name string) string { return name }).TrackScroll(scroll).Style(s.Grow(1), s.MinHeight(0))
}

func (a *workspace) nodeHeader(pal *palette, state *proxy.Snapshot, name string, groups []string, selected ui.Reader[string], narrow bool) {
	group := state.Proxies[name]
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true), s.Height(max(66, fontPx(54))), s.Padding(0, pageInset)).Children(func() {
		var lead ui.Element
		if narrow {
			open := ui.NewSignal(false)
			lead = ui.ButtonBase().Key("choose-group").Label(a.tr("切换代理组")).Style(s.Radius(14), s.Hover(s.Background(pal.rowHover))).OnClick(func() { open.Set(!open.Peek()) })
			ui.PopoverBase(lead, open, func(panel ui.Element) {
				menuPanel(panel, pal).Style(s.Width(300), s.Height(min(330, float32(len(groups))*max(64, fontPx(54))+18)))
				a.groupList(pal, state, groups, selected, open, nil)
			}, popupPlacement(s.Start))
		} else {
			lead = ui.Row()
		}
		lead.Style(s.Grow(1), s.MinWidth(0), s.Gap(11), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(42), s.Height(42), s.NoShrink(true), s.Radius(12), s.Background(pal.chip), s.Align(s.Center), s.Justify(s.Center)).Children(func() { groupGlyph(pal, name, group.Type) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text(extractFlaggedName(name).name).Style(s.FontSize(fontPx(19)), s.FontWeight(650), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				label := a.tr("手动选择")
				if !strings.EqualFold(group.Type, "Selector") {
					label = nodeTypeDisplayName(group.Type) + " · " + a.tr("只读")
				}
				if group.Now != "" {
					label += "  ·  " + extractFlaggedName(group.Now).name
					if next := state.Proxies[group.Now].Now; next != "" && next != group.Now {
						label += " → " + extractFlaggedName(next).name
					}
				}
				ui.Text(label).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
			if narrow {
				symbol("updown", 16).Style(s.TextColor(pal.textMuted))
			}
		})
		a.deskAction(pal, "measure-group-"+name, "zap", "本组测速").Style(s.Background(pal.chip)).Disabled(func() bool { return a.busy.Get() || len(group.All) == 0 }).OnClick(func() { a.measure(group.All) })
	})
}

func (a *workspace) nodeGrid(pal *palette, state *proxy.Snapshot, name string, nodes []proxy.Member, scroll *ui.ScrollState, width func() float32) {
	group := state.Proxies[name]
	writable := strings.EqualFold(group.Type, "Selector")
	host := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0))
	columns := ui.NewMemo(func() int {
		if a.layout.Get() == "列表" {
			return 1
		}
		return min(4, max(1, int((width()+10)/fontPx(276))))
	})
	host.Children(func() {
		ui.Dynamic(func() {
			n := columns.Get()
			rows := make([]int, (len(nodes)+n-1)/n)
			for i := range rows {
				rows[i] = i * n
			}
			items := ui.NewSignalFunc(rows, slices.Equal)
			height := max(72, fontPx(59))
			list := ui.List(items, func(i int) int { return i }, func(first int, _ ui.ListRow) {
				ui.Row().Style(s.Height(height), s.Width(s.Fill), s.Gap(10), s.Padding(2, pageInset, 7, pageInset), s.Align(s.Stretch)).Children(func() {
					for i := first; i < first+n; i++ {
						if i >= len(nodes) {
							ui.Spacer().Style(s.Grow(1), s.Basis(0))
							continue
						}
						member := nodes[i]
						a.proxyNodeCard(pal, name, member, state.Proxies[string(member)], group.Now == string(member), writable)
					}
				})
			})
			list.RowHeight(height).Key("node-list-"+name).TrackScroll(scroll).Style(s.Grow(1), s.MinHeight(0))
		})
	})
}

func (a *workspace) proxyNodeCard(pal *palette, group string, member proxy.Member, p proxy.Node, active, writable bool) {
	node := string(member)
	info := extractFlaggedName(node)
	bg := pal.chip
	if active {
		bg = pal.rowSelected
	}
	ui.Row().Key("node-"+node).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(5), s.Radius(14), s.Padding(0, 10, 0, 12), s.Background(bg), s.Hover(s.Background(bg.Mix(pal.text, .04)))).Children(func() {
		body := ui.ButtonBase().Key("node-body-"+node).Label(node).Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Gap(10), s.Align(s.Center), s.Justify(s.Start))
		body.Children(func() {
			ui.Box().Style(s.Width(34), s.Height(34), s.NoShrink(true), s.Radius(11), s.Align(s.Center), s.Justify(s.Center), s.Background(pal.card)).Children(func() {
				switch {
				case active:
					ui.Box().Style(s.Width(34), s.Height(34), s.Radius(11), s.Background(pal.text), s.Align(s.Center), s.Justify(s.Center)).Children(func() { symbol("check", 17).Style(s.TextColor(pal.card)) })
				case info.code != "":
					ui.Text(info.code).Style(s.TextColor(pal.text), s.FontSize(fontPx(12)), s.FontWeight(600), s.SingleLine(true))
				case p.All != nil:
					groupGlyph(pal, node, p.Type)
				default:
					symbol("globe", 16).Style(s.TextColor(pal.textMuted))
				}
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(info.name).Style(s.FontSize(fontPx(14.5)), s.FontWeight(550), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				ui.Text(nodeTypeDisplayName(p.Type)).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
		})
		if writable && !active {
			body.Disabled(a.busy).OnClick(func() { a.switchNode(group, node) })
		}
		latency, tone := nodeLatencyLabel(p)
		if tone == latencyPing {
			latency = "测试"
		}
		color := pal.textMuted
		if tone == latencyTimeout {
			color = pal.danger
		}
		ui.ButtonBase().Key("measure-"+group+"-"+node).Label(a.tr(latency)).Tooltip(a.tr("测试")).Disabled(a.busy).Style(s.Radius(14), s.Height(28), s.Padding(0, 9), s.Align(s.Center), s.NoShrink(true), s.Background(pal.card.Alpha(.8)), s.Hover(s.Background(pal.card))).Children(func() {
			ui.Text(a.tr(latency)).Style(s.FontSize(fontPx(12)), s.FontFeatures("tnum"), s.FontWeight(500), s.TextColor(color), s.SingleLine(true))
		}).OnClick(func() { a.measure([]proxy.Member{member}) })
	})
}

func (a *workspace) switchNode(group, node string) {
	a.operation("切换节点", func(ctx context.Context, c *controller.Client) error { return c.SelectProxy(ctx, group, node) })
}
