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
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const proxyPageCollapsed = 2

type proxyPageKey struct {
	group  string
	member proxy.Member // Empty for the group header.
}

type proxyPageRow struct {
	key                   proxyPageKey
	kind                  string
	foldable, open, empty bool
}

func (a *session) proxiesPage() {
	query, order := ui.NewSignal(""), ui.NewSignal("原始顺序")
	hideTimeout := ui.NewSignal(false)
	expanded := ui.NewSet[string]()
	scroll := ui.NewScrollState()
	probes := proxyPageProbes{session: a, ctx: a.pageContext(), pending: ui.NewSet[proxy.Member]()}
	ui.Watch(func() [2]string { return [2]string{query.Get(), order.Get()} }, func(_, _ [2]string) { scroll.ScrollTo(0, 0) })
	ui.Watch(hideTimeout.Get, func(_, _ bool) { scroll.ScrollTo(0, 0) })
	rows := ui.NewMemoFunc(func() []proxyPageRow {
		snap := a.data.Get()
		term, sort := strings.ToLower(strings.TrimSpace(query.Get())), order.Get()
		hide := hideTimeout.Get()
		var items []proxyPageRow
		for _, group := range snap.Groups {
			parent := snap.Proxies[group]
			members := panel.Members(snap, group, term, sort)
			if hide {
				// The default order may share the controller's slice. Keep
				// untested nodes so the user can still probe them.
				members = slices.DeleteFunc(slices.Clone(members), func(member proxy.Member) bool {
					node := snap.Proxies[string(member)]
					return len(node.History) > 0 && node.Delay() <= 0
				})
			}
			if term != "" && len(members) == 0 && !strings.Contains(strings.ToLower(group), term) {
				continue
			}
			foldable := term == "" && len(members) > proxyPageCollapsed
			open := !foldable || expanded.Has(group)
			items = append(items, proxyPageRow{key: proxyPageKey{group: group}, kind: parent.Type, foldable: foldable, open: open, empty: len(parent.All) == 0})
			if !open {
				members = members[:proxyPageCollapsed]
			}
			for _, member := range members {
				items = append(items, proxyPageRow{key: proxyPageKey{group, member}, kind: parent.Type})
			}
		}
		return items
	}, nil)
	fold := ui.NewMemo(func() string {
		label := ""
		for _, item := range rows.Get() {
			if item.foldable {
				if !item.open {
					return "全部展开"
				}
				label = "全部收起"
			}
		}
		return label
	})
	ui.Row().Style(row, s.NoShrink(true)).Children(func() {
		ui.TextInput(query).Label("搜索代理组或节点").Placeholder("搜索代理组或节点").Style(s.Grow(1), s.MinWidth(145), s.Height(36))
		ui.Select(order, []string{"原始顺序", "按名称", "按延迟"}).Label("排序").Style(s.Width(120), s.MaxWidth(s.Fill))
		ui.Toggle(hideTimeout, "隐藏超时")
		ui.Button("全部测速").Disabled(func() bool {
			snap := a.data.Get()
			for _, name := range snap.Groups {
				if len(snap.Proxies[name].All) != 0 {
					return false
				}
			}
			return true
		}).OnClick(func() {
			snap := a.data.Peek()
			var members []proxy.Member
			for _, name := range snap.Groups {
				members = append(members, snap.Proxies[name].All...)
			}
			probes.enqueue(members)
		})
		ui.Show(func() bool { return fold.Get() != "" }, func() {
			ui.Button(fold.Get).OnClick(func() {
				if fold.Peek() == "全部展开" {
					expanded.Replace(a.data.Peek().Groups...)
				} else {
					expanded.Clear()
				}
				scroll.ScrollTo(0, 0)
			})
		})
	})
	ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
		ui.Text(func() string {
			if len(a.data.Get().Groups) == 0 {
				return "暂无代理组"
			}
			return "没有匹配的节点"
		}).Style(muted)
	})
	list := ui.List(rows.Get, func(item proxyPageRow) proxyPageKey { return item.key }, func(item proxyPageRow, _ ui.ListRow) {
		ui.Column().Style(s.Width(s.Fill), s.Height(52), s.Padding(0, 0, 6, 0)).Children(func() {
			if item.key.member == "" {
				a.proxyPageHeading(item, expanded, &probes)
			} else {
				a.proxyPageNode(item, &probes)
			}
		})
	})
	list.RowHeight(52).Element.Label("代理组和节点").TrackScroll(scroll).Style(body)
}

func (a *session) proxyPageHeading(item proxyPageRow, expanded *ui.Set[string], probes *proxyPageProbes) {
	group := item.key.group
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(0, 4)).Children(func() {
		name := func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(group).Style(heading, s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				ui.Show(func() bool { return a.data.Get().Proxies[group].Now != "" }, func() {
					ui.Text(func() string {
						snap := a.data.Get()
						now := snap.Proxies[group].Now
						if exit := snap.ExitNode(group); exit != "" && exit != now {
							return now + " → " + exit
						}
						return "当前 · " + now
					}).Style(muted, s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				})
			})
		}
		if item.foldable {
			text := "展开"
			if item.open {
				text = "收起"
			}
			ui.ButtonBase().Label(group).Expanded(item.open).Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Radius(8), s.Padding(0, 4),
				s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				name()
				ui.Text(text).Style(muted, s.NoShrink(true))
			}).OnClick(func() { expanded.Toggle(group) })
		} else {
			name()
		}
		if item.empty {
			ui.Text("暂无节点").Style(muted, s.NoShrink(true))
		}
		ui.Button("本组测速").Label("本组测速 · " + group).Disabled(item.empty).OnClick(func() {
			probes.enqueue(a.data.Peek().Proxies[group].All)
		})
	})
}

func (a *session) proxyPageNode(item proxyPageRow, probes *proxyPageProbes) {
	group, member := item.key.group, item.key.member
	node := string(member)
	pal := dashboard.Colors(ui.Current().Theme().Dark)
	name := dashboard.ExtractName(node)
	card, chip := panel.NodeCard(browserStyle, a.data, group, member, true, name.Name, func() string {
		snap := a.data.Get()
		kind := snap.Proxies[node].Type
		switch strings.ToLower(kind) {
		case "selector":
			kind = "选择组"
		case "urltest", "url-test":
			kind = "自动组"
		}
		if exit := snap.ExitNode(node); exit != "" {
			return kind + " → " + exit
		}
		return kind
	}, func() {
		if name.Code != "" || a.data.Peek().Proxies[node].All == nil {
			ui.Image(dashboard.FlagSVG(name.Code)).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(pal.TextMuted))
		} else {
			dashboard.Symbol("folder", 18).Style(s.TextColor(pal.TextMuted))
		}
	}, func() ui.Element {
		value := ui.NewMemo(func() dashboard.Reading {
			p := a.data.Get().Proxies[node]
			if len(p.History) == 0 {
				return dashboard.Reading{Label: "Ping", Tone: dashboard.LatencyPing}
			}
			label, tone := dashboard.MeasuredLatencyLabel(p.Delay())
			return dashboard.Reading{Label: label, Tone: tone}
		})
		return dashboard.LatencyChip(pal, group, member, "测试", value, func() bool { return probes.pending.Has(member) }, func() { probes.enqueue([]proxy.Member{member}) }).Label("测速 · " + group + " / " + node)
	}, func(group, node string) {
		a.group.Set(group)
		a.refresh(func(ctx context.Context) error { return a.client.SelectProxy(ctx, group, node) })
	})
	dashboard.StyleNode(pal, card, chip, a.data, group, node)
}

// Only the mounted proxy page owns this queue. Network workers never access it.
type proxyPageProbes struct {
	session *session
	ctx     context.Context
	queue   proxy.Measurements
	pending *ui.Set[proxy.Member]
}

func (p *proxyPageProbes) enqueue(names []proxy.Member) {
	if len(names) == 0 || p.ctx.Err() != nil {
		return
	}
	p.queue.Enqueue(names)
	for _, name := range names {
		if p.queue.Pending(name) {
			p.pending.Add(name)
		}
	}
	p.start()
}

func (p *proxyPageProbes) start() {
	a := p.session
	for {
		member, ok := p.queue.Next()
		if !ok {
			return
		}
		result := proxy.Measurement{Exit: a.data.Peek().ExitNode(string(member))}
		a.run(p.ctx, func(ctx context.Context) error {
			result.Delay = a.client.Probe(ctx, member)
			return nil
		}, func(error) {
			if next := p.queue.Finish(member, result, a.data.Peek()); next != nil {
				a.data.Set(next)
			}
			p.pending.Delete(member)
			p.start()
		})
	}
}
