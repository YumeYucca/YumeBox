// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"strings"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/proxy"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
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

func (a *workspace) measureAll(state *proxy.Snapshot) {
	var names []proxy.Member
	for _, key := range state.Groups {
		names = append(names, state.Proxies[key].All...)
	}
	a.measure(names)
}

func (a *workspace) proxies(pal *palette) {
	state := a.data.Get()
	if state == nil {
		local := a.local.Peek()
		if a.busy.Peek() {
			title := "正在加载"
			if task := a.task.Peek(); task != "" {
				title = a.tr(task)
			}
			a.emptyStateFill(pal, pal.card, "proxy-empty", title, "")
			return
		}
		if local.Phase == engine.Running {
			a.emptyStateFill(pal, pal.card, "proxy-empty", a.tr("正在加载"), a.problem.Peek())
			return
		}
		if a.problem.Peek() != "" {
			a.emptyStateFill(pal, pal.card, "proxy-empty", a.tr("启动失败"), a.problem.Peek())
			return
		}
		if a.library.Get().Active == "" {
			a.emptyStateFill(pal, pal.card, "proxy-empty", a.tr("导入第一份配置"), "")
			return
		}
		a.emptyStateFill(pal, pal.card, "proxy-empty", a.tr("已停止"), "")
		return
	}
	if len(state.Groups) == 0 {
		a.emptyStateFill(pal, pal.card, "proxy-empty", a.tr("当前配置没有代理组"), "")
		return
	}
	scrollArea("proxy-groups", nil, func() {
		contentColumn(980).Gap(10).Padding(2, 0, 12, 0).Children(func() {
			for _, name := range state.Groups {
				a.proxyGroupSection(pal, state, name)
			}
		})
	}).Grow(1).MinHeight(0)
}

func (a *workspace) proxyGroupSection(pal *palette, state *proxy.Snapshot, name string) {
	group := state.Proxies[name]
	current := state.Proxies[group.Now]
	route := extractFlaggedName(group.Now).name
	if route == "" {
		route = "—"
	} else if current.Now != "" && current.Now != group.Now {
		route += " → " + extractFlaggedName(current.Now).name
	}
	open := a.proxyOpen[name]
	card := layout.Block(appCtx.Key("proxy-group-"+name), layout.BlockProps{Variant: layout.BlockFilled}).
		FillWidth().MinWidth(0).Radius(workspaceCardRadius).Padding(12, 14).Gap(10).AlignItems(ui.Stretch)
	interacted := false
	card.Children(func() {
		header := layout.Block(appCtx.Key("proxy-group-header"), layout.BlockProps{Variant: layout.BlockBorderless, Clickable: true}).
			Row().FillWidth().MinWidth(0).Radius(8).Padding(2, 4).Gap(12).AlignItems(ui.Center).Label(name)
		header.Children(func() {
			groupGlyph(header, name, group.Type)
			ui.Column(appCtx).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Row(appCtx).AlignItems(ui.Center).Gap(8).Children(func() {
					display.Text(appCtx, name, display.TextProps{Strong: true, FontSize: fontPx(15), Rows: 1}).Tooltip(name)
					display.Text(appCtx, group.Type, display.TextProps{Type: display.TextSecondary, FontSize: fontPx(12), Rows: 1})
					display.Tag(appCtx, fmt.Sprintf("%d", len(group.All)), display.TagProps{Variant: display.TagFilled, Size: theme.Small})
				})
				display.Text(appCtx, route, display.TextProps{FontSize: fontPx(13), Rows: 1}).Tooltip(route)
			})
			if group.Now != "" {
				target := current
				if len(target.History) == 0 {
					target = group
				}
				a.delayBadge(pal, target)
			}
			test := action.ActionIcon(appCtx, symbols["zap"], action.ActionIconProps{
				Size: theme.Small, BlockSize: 28, GlyphSize: 15, Title: a.tr("本组测速"),
			}).Disabled(a.busy.Get()).Tooltip(a.tr("本组测速"))
			if test.Clicked() {
				interacted = true
				a.measure(group.All)
			}
			chevron := "chevron-right"
			if open {
				chevron = "chevron-down"
			}
			symbol(chevron, 16).TextColor(pal.textMuted)
		})
		if header.Clicked() && !interacted {
			if a.proxyOpen == nil {
				a.proxyOpen = map[string]bool{}
			}
			a.proxyOpen[name] = !open
			a.group.Set(name)
			appCtx.Invalidate()
		}
		if !open {
			return
		}
		workspaceRule(pal)
		if len(group.All) == 0 {
			a.emptyState(pal, pal.chip, "proxy-nodes-"+name, a.tr("暂无节点"), "")
			return
		}
		layout.Grid(appCtx, layout.GridProps{MaxItemWidth: 300, MaxColumns: 3, Gap: 8}).Children(func() {
			writable := strings.EqualFold(group.Type, "Selector")
			for _, member := range group.All {
				a.proxyNodeCard(pal, name, member, state.Proxies[string(member)], group.Now == string(member), writable)
			}
		})
	})
}

func (a *workspace) proxyNodeCard(pal *palette, group string, member proxy.Member, p proxy.Node, active, writable bool) {
	node := string(member)
	info := extractFlaggedName(node)
	investigated := false
	clickable := writable && !active && !a.busy.Get()
	card := layout.Block(appCtx.Key("node-"+node), layout.BlockProps{Variant: layout.BlockBorderless, Clickable: clickable}).
		Row().FillWidth().MinWidth(0).Radius(8).Padding(8, 10).Gap(8).AlignItems(ui.Center).Label(node).
		Cursor(ui.CursorPointer)
	if active {
		card.Background(pal.rowSelected)
	}
	card.Children(func() {
		ui.Image(appCtx, flagSVG(info.code)).Width(24).Height(24).Shrink(0)
		ui.Column(appCtx).Grow(1).MinWidth(0).Gap(2).Children(func() {
			display.Text(appCtx, info.name, display.TextProps{Strong: true, FontSize: fontPx(14), Rows: 1}).Tooltip(node)
			display.Text(appCtx, nodeTypeDisplayName(p.Type), display.TextProps{Type: display.TextSecondary, FontSize: fontPx(12), Rows: 1})
		})
		if active {
			ui.Icon(appCtx, symbols["check"]).FontSize(15).Shrink(0).TextColor(pal.accent)
		}
		latency, tone := nodeLatencyLabel(p)
		if tone == latencyPing {
			latency = "测试"
		}
		color := latencyColor(pal, tone)
		measure := action.Button(appCtx.Key("measure"), a.tr(latency), action.ButtonProps{Size: theme.Small, Variant: action.Text}).
			Shrink(0).Disabled(a.busy.Get()).Tooltip(a.tr("测试")).TextColor(color).Background(color.Alpha(.12))
		if measure.Clicked() {
			investigated = true
			a.measure([]proxy.Member{member})
		}
	})
	if card.Clicked() && !investigated && clickable {
		a.switchNode(group, node)
	}
}

func latencyColor(pal *palette, tone latencyTone) ui.Color {
	switch tone {
	case latencyFast:
		return pal.success
	case latencyModerate:
		return pal.attention
	case latencySlow:
		return theme.TokensOf(appCtx).Purple
	case latencyTimeout:
		return pal.danger
	default:
		return pal.textMuted
	}
}

func (a *workspace) switchNode(group, node string) {
	a.operation("切换节点", func(ctx context.Context, c *controller.Client) error { return c.SelectProxy(ctx, group, node) })
}
