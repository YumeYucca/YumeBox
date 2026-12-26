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

package ui

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Empty group means the toolbar, empty member means a batch button.
type probeSource struct {
	group  string
	member proxy.Member
}

type proxyTests struct {
	ctx      context.Context
	queue    proxy.Measurements
	running  *ui.Set[proxy.Member]
	sources  *ui.Set[probeSource]
	pending  map[probeSource]map[proxy.Member]bool
	ordered  *Signal[*proxy.Snapshot]
	readings map[proxy.Member]*Signal[*proxy.Measurement]
}

func (t *proxyTests) reading(name proxy.Member) *Signal[*proxy.Measurement] {
	if t.readings[name] == nil {
		t.readings[name] = NewSignal[*proxy.Measurement](nil)
	}
	return t.readings[name]
}

func (t *proxyTests) measuring(source probeSource) bool {
	if !t.running.Has(source.member) {
		return false
	}
	// A completed member can be tested again while the rest of a batch runs.
	for _, request := range [...]probeSource{source, {group: source.group}, {}} {
		if t.sources.Has(request) && t.pending[request][source.member] {
			return true
		}
	}
	return false
}

func (a *workspace) measure(source probeSource, names []proxy.Member) {
	t := a.latencyTests
	if t == nil || t.ctx.Err() != nil || a.data.Peek() == nil {
		return
	}
	t.queue.Enqueue(names)
	// The queue shares probes by name, but only the initiating controls animate.
	waiting := make(map[proxy.Member]bool)
	for _, name := range names {
		if t.queue.Pending(name) {
			waiting[name] = true
		}
	}
	if len(waiting) > 0 {
		t.pending[source] = waiting
		t.sources.Add(source)
	}
	a.startProbes(t)
}

func (a *workspace) startProbes(t *proxyTests) {
	client := a.client
	for {
		name, ok := t.queue.Next()
		if !ok {
			return
		}
		t.running.Add(name)
		exit := a.data.Peek().ExitNode(string(name))
		a.workers.Go(func() {
			result := proxy.Measurement{Exit: exit, Delay: client.Probe(t.ctx, name)}
			a.update(func() {
				if t != a.latencyTests || t.ctx.Err() != nil {
					return
				}
				t.running.Delete(name)
				for source, waiting := range t.pending {
					delete(waiting, name)
					if len(waiting) == 0 {
						delete(t.pending, source)
						t.sources.Delete(source)
					}
				}
				t.reading(name).Set(&result)
				if next := t.queue.Finish(name, result, t.ordered.Peek()); next != nil {
					// Only a delay-sorted list needs to lay out again after a batch.
					t.ordered.Set(next)
					return
				}
				a.startProbes(t)
			})
		})
	}
}

const (
	proxyGap      = workspaceCardGap
	proxyMinWidth = 180
	proxyMaxWidth = 244
	proxyInset    = 16
)

type proxyGrid struct {
	columns, limit int
	list           bool
}

func (a *workspace) proxyGrid() proxyGrid {
	if a.layout.Get() == "列表" {
		return proxyGrid{columns: 1, limit: 2, list: true}
	}
	width := a.paneWidth() - 2*(pageInset+proxyInset)
	n := min(5, max(1, int((width+proxyGap)/(max(proxyMinWidth, fontPx(proxyMinWidth))+proxyGap))))
	return proxyGrid{columns: n, limit: n}
}

type proxySection struct {
	name         string
	members      []proxy.Member
	reveal       *ui.Animated
	animatedRows int
}

type proxyRow struct {
	section         *proxySection
	first           int
	open            bool
	last, endOfList bool
}

func proxyMembers(state *proxy.Snapshot, name, term, order string) []proxy.Member {
	if term != "" && containsFold(name, term) {
		term = ""
	}
	if term == "" && order == "原始顺序" {
		return state.Proxies[name].All
	}
	return state.Members(name, term, order)
}

func proxySections(state *proxy.Snapshot, term, order string) []*proxySection {
	groups := make([]*proxySection, 0, len(state.Groups))
	for _, name := range state.Groups {
		members := proxyMembers(state, name, term, order)
		if len(members) == 0 && term != "" && !containsFold(name, term) {
			continue
		}
		groups = append(groups, &proxySection{name: name, members: members})
	}
	return groups
}

func (a *workspace) proxyChoices(term string) *Signal[map[string]bool] {
	if term != "" {
		return a.expandedResults
	}
	return a.expandedGroups
}

func proxyExpanded(choices map[string]bool, name string, searching bool) bool {
	if open, chosen := choices[name]; chosen {
		return open
	}
	return searching
}

// Only animate enough rows to cover the window. Mounting every row at
// zero height would defeat virtualization for large groups.
func (grid proxyGrid) animate(groups []*proxySection, choices *Signal[map[string]bool], searching bool, height float32) {
	screenRows := 1 + int(ui.Untrack(func() float32 { return ui.Current().Size().Get().Height })/(height+proxyGap))
	for _, group := range groups {
		extra := len(group.members) - grid.limit
		if extra <= 0 {
			continue
		}
		group.animatedRows = min(screenRows, (extra+grid.columns-1)/grid.columns)
		group.reveal = ui.AnimateTo(func() float32 {
			if proxyExpanded(choices.Get(), group.name, searching) {
				return float32(group.animatedRows)
			}
			return 0
		}, pageMotion)
	}
}

func (grid proxyGrid) rows(groups []*proxySection) []proxyRow {
	var rows []proxyRow
	for _, group := range groups {
		count := len(group.members)
		if group.reveal != nil {
			if !group.reveal.Settled() {
				count = min(count, grid.limit+grid.columns*group.animatedRows)
			} else if group.reveal.Get() == 0 {
				count = grid.limit
			}
		}
		open := count > grid.limit
		for i := 0; i < max(1, count); i += grid.columns {
			rows = append(rows, proxyRow{section: group, first: i, open: open, last: i+grid.columns >= count})
		}
	}
	rows[len(rows)-1].endOfList = true
	return rows
}

func (group *proxySection) revealedHeight(offset int, height float32) float32 {
	inset := float32(proxyGap)
	if offset+1 == group.animatedRows {
		inset = proxyInset
	}
	return (height + inset) * min(1, max(0, group.reveal.Get()-float32(offset)))
}

// A partial row and the row above it share the same bottom curve. Paint
// enough of the group for the full radius, clipped to each virtual row.
type proxyRevealSurface struct {
	cardSurface
	below float32
}

func (m proxyRevealSurface) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	group := box
	group.H += m.below
	if extra := 2*workspaceCardRadius - group.H; extra > 0 {
		group.Y -= extra
		group.H += extra
	}
	radii[2], radii[3] = workspaceCardRadius, workspaceCardRadius
	p.Clip(box, 0, func() { m.cardSurface.PaintMaterial(p, group, radii) })
}

func (row proxyRow) surface(pal *palette, grid proxyGrid, height float32) ui.Element {
	var top, bottom, before, after float32
	inset := float32(proxyGap)
	if row.first == 0 {
		top, before = workspaceCardRadius, pageInset
	}
	if row.last {
		bottom, inset = workspaceCardRadius, proxyInset
	}
	if row.endOfList {
		after = pageInset
	}
	slice := ui.Column().Style(
		s.AlignSelf(s.Stretch), s.MinWidth(0), s.Margin(before, pageInset, after, pageInset),
		s.Radius(top, top, bottom, bottom),
	)
	base := cardSurface{fill: pal.group}
	group := row.section
	offset := (row.first - grid.limit) / grid.columns
	if !row.open || offset < -1 || offset >= group.animatedRows {
		return slice.Material(base).Style(s.Padding(0, proxyInset, inset, proxyInset))
	}
	slice.MaterialFunc(func() ui.Material {
		if group.reveal.Settled() {
			return base
		}
		// Only the next row can be short enough to share a corner.
		below := group.revealedHeight(offset+1, height)
		if below >= height {
			return base
		}
		return proxyRevealSurface{cardSurface: base, below: below}
	})
	if offset == -1 {
		return slice.Style(s.Padding(func() s.Edges {
			gap := proxyInset - (proxyInset-proxyGap)*min(1, group.reveal.Get())
			return s.Pad(0, proxyInset, gap, proxyInset)
		}))
	}
	slice.Style(s.Padding(0, proxyInset), s.MinHeight(0), s.Height(func() float32 {
		if group.reveal.Settled() {
			return height + inset
		}
		return group.revealedHeight(offset, height)
	}))
	// Clip the full-size nodes above the moving bottom edge.
	var nodes ui.Element
	slice.Children(func() {
		nodes = ui.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.MarginBottom(inset), s.Overflow(s.Clip))
	})
	return nodes
}

type proxyListData struct {
	state *proxy.Snapshot
	tests *proxyTests
	order string
}

// Controller reads replace the snapshot even when only a selection changed.
// Keep the virtual list, scroll position and animated rows alive in that case.
func sameProxyLayout(a, b proxyListData) bool {
	if a.tests != b.tests || a.order != b.order {
		return false
	}
	if a.state == b.state {
		return true
	}
	if a.state == nil || b.state == nil || !slices.Equal(a.state.Groups, b.state.Groups) {
		return false
	}
	delayChanged := false
	if !maps.EqualFunc(a.state.Proxies, b.state.Proxies, func(x, y proxy.Node) bool {
		delayChanged = delayChanged || x.Delay() != y.Delay()
		return x.Type == y.Type && x.Icon == y.Icon && slices.Equal(x.All, y.All)
	}) {
		return false
	}
	if a.order == "按延迟" && delayChanged {
		for _, group := range a.state.Groups {
			if !slices.Equal(a.state.Members(group, "", a.order), b.state.Members(group, "", b.order)) {
				return false
			}
		}
	}
	return true
}

func (a *workspace) proxies(pal *palette) {
	scroll := a.scrolls.forPage("代理")
	grid := ui.NewMemo(a.proxyGrid)
	type filters struct{ term, order, layout string }
	ui.Watch(func() filters {
		return filters{a.search.Get(), a.order.Get(), a.layout.Get()}
	}, func(next, prev filters) {
		if next.term != prev.term {
			a.expandedResults.Set(map[string]bool{})
		}
		if prev != (filters{}) {
			scroll.ScrollTo(0, 0)
		}
	})
	data := ui.NewMemoFunc(func() proxyListData {
		state, order := a.data.Get(), a.order.Get()
		if state != nil && order == "按延迟" {
			state = a.latencyTests.ordered.Get()
		}
		return proxyListData{state, a.latencyTests, order}
	}, sameProxyLayout)
	ui.Dynamic(func() {
		view := data.Get()
		state := view.state
		if state == nil || len(state.Groups) == 0 {
			a.proxyEmpty(pal, state == nil)
			return
		}
		term := strings.TrimSpace(a.search.Get())
		groups := proxySections(state, term, view.order)
		if len(groups) == 0 {
			a.emptyStateFill(pal, pal.card, "proxy-search", emptySceneSearch, a.tr("无结果"), "", func() ui.Element {
				return actionBtn("clear-node-search", a.tr("清空搜索"), pal).OnClick(func() { a.search.Set("") })
			})
			return
		}
		choices := a.proxyChoices(term)
		layout := grid.Get()
		height := max(66, fontPx(42)+24)
		if layout.list {
			height = max(48, fontPx(30)+18)
		}
		layout.animate(groups, choices, term != "", height)
		var scrollAfterOpen *proxySection
		type rowKey struct {
			group string
			first int
		}
		scrollViewport(scroll, func() ui.Element {
			var list *ui.ListElement[proxyRow, rowKey]
			list = ui.List(func() []proxyRow {
				return layout.rows(groups)
			}, func(row proxyRow) rowKey {
				return rowKey{row.section.name, row.first}
			}, func(row proxyRow, item ui.ListRow) {
				group := row.section
				row.surface(pal, layout, height).Children(func() {
					if row.first == 0 {
						if group.reveal != nil {
							ui.Watch(group.reveal.Settled, func(done, _ bool) {
								if done && scrollAfterOpen == group && group.reveal.Peek() > 0 {
									scrollAfterOpen = nil
									list.ScrollTo(item.Index()+layout.limit/layout.columns, 0, navMotion)
								}
							})
						}
						a.proxyGroupHeader(pal, state.Proxies[group.name], row, func() {
							next := maps.Clone(choices.Peek())
							next[group.name] = !proxyExpanded(next, group.name, term != "")
							scrollAfterOpen = nil
							if next[group.name] {
								scrollAfterOpen = group
							}
							choices.Set(next)
						})
					}
					if len(group.members) == 0 {
						ui.Text(a.tr("暂无节点")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.Padding(4, 5))
						return
					}
					ui.Row().Style(s.Width(s.Fill), s.Height(height), s.NoShrink(true), s.Gap(proxyGap), s.Align(s.Stretch), s.Justify(s.Center)).Children(func() {
						for col := range layout.columns {
							cell := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
							if !layout.list {
								cell.Style(s.MaxWidth(max(proxyMaxWidth, fontPx(proxyMaxWidth))))
							}
							if i := row.first + col; i < len(group.members) {
								cell.Children(func() { a.proxyNodeCard(pal, state, group.name, group.members[i], layout.list) })
							}
						}
					})
				})
			})
			list.EstimatedRowHeight(height + proxyGap)
			return list.Element.Key("proxy-browser")
		})
	})
}

func (a *workspace) proxyEmpty(pal *palette, offline bool) {
	scene, title, detail := emptySceneOffline, "启动内核后查看代理组和节点", ""
	var action func() ui.Element
	switch {
	case !offline:
		scene, title = emptySceneInbox, "当前配置没有代理组"
	case ui.NewMemo(a.blocked(runtimeTask | snapshotTask | remoteTask)).Get():
		title = "正在加载"
	case a.client != nil:
		title = "节点刷新失败，请重试"
		action = func() ui.Element {
			return actionBtn("proxy-retry", a.tr("重试"), pal).OnClick(func() { a.operation("刷新", nil, nil) })
		}
	case a.remote.Get():
		title, detail = "未连接", a.tr(a.controllerError.Get())
		action = func() ui.Element {
			return actionBtn("proxy-controller", a.tr("控制器"), pal).OnClick(func() { a.openSettings("controller") })
		}
	case a.local.Get().Phase == engine.Failed:
		title = "启动失败"
		if a.library.Get().Active != "" {
			action = func() ui.Element {
				return primaryBtn("proxy-start", a.tr("启动"), pal).Disabled(a.blocked(runtimeChange)).OnClick(a.start)
			}
		}
	case a.library.Get().Active == "":
		scene, title, detail = emptySceneInbox, "导入第一份配置", a.tr("拖入 YAML 文件，或添加订阅链接。")
		action = func() ui.Element {
			return primaryBtn("proxy-import", a.tr("导入"), pal).OnClick(a.importProfile)
		}
	default:
		action = func() ui.Element {
			return primaryBtn("proxy-start", a.tr("启动"), pal).Disabled(a.blocked(runtimeChange)).OnClick(a.start)
		}
	}
	a.emptyStateFill(pal, pal.card, "proxy-empty", scene, a.tr(title), detail, action)
}

func (a *workspace) proxyNodeCard(pal *palette, state *proxy.Snapshot, group string, member proxy.Member, listMode bool) {
	node := string(member)
	p := state.Proxies[node]
	parent := state.Proxies[group]
	active := ui.NewMemo(func() bool {
		snap := a.data.Get()
		return snap != nil && snap.Proxies[group].Now == node
	})
	var info displayPresentation
	var detail string
	if p.All == nil {
		info = proxyDisplayPresentation(node)
		detail = nodeTypeDisplayName(p.Type)
	} else {
		info.displayName = proxyGroupLabel(node)
		detail = a.proxyGroupType(p.Type)
	}
	var card ui.Element
	if listMode {
		card = ui.Row().Style(s.Align(s.Center))
	} else {
		card = ui.Column().Style(s.Justify(s.Center))
	}
	card.Key(fmt.Sprintf("node-%q-%q", group, node)).Label(node).Checked(active.Get).Style(
		s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Gap(5),
		s.Padding(0, 12), s.Radius(listCardRadius),
	)
	surface := cardSurface{fill: pal.node}
	if strings.EqualFold(parent.Type, "Selector") {
		surface.hover, surface.pressed = pal.nodeHover, pal.nodePressed
		card.Focusable().Role(ui.RoleButton).OnClick(func() {
			if active.Peek() {
				return
			}
			a.switchNode(group, node)
		})
	}
	var chip ui.Element
	card.Children(func() {
		top := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0))
		if listMode {
			top.Style(s.Grow(1), s.Basis(0))
		} else {
			top.Style(s.Width(s.Fill))
		}
		top.Children(func() {
			if p.All == nil {
				ui.Image(flagSVG(info.countryCode)).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(pal.textMuted))
			} else {
				groupGlyph(pal, node, p, 18)
			}
			ui.Text(info.displayName).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(14)), s.FontWeight(600), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		})
		bottom := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0))
		if listMode {
			bottom.Style(s.Grow(1), s.Basis(0))
		} else {
			bottom.Style(s.Width(s.Fill))
		}
		bottom.Children(func() {
			ui.Text(func() string {
				if p.All == nil {
					return detail
				}
				snap := a.data.Get()
				if snap == nil {
					return detail
				}
				if exit := snap.ExitNode(node); exit != "" {
					return detail + " → " + extractFlaggedName(exit).name
				}
				return detail
			}).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			chip = a.nodeLatencyChip(pal, group, member)
		})
	})
	// mygo also hovers the button's ancestors. Only the chip should react here.
	overChip := ui.NewSignal(false)
	chip.OnHover(overChip.Set)
	card.MaterialFunc(func() ui.Material {
		if active.Get() {
			return cardSurface{fill: pal.node, outline: pal.text, outlinePx: .75}
		}
		if overChip.Get() {
			return cardSurface{fill: pal.node}
		}
		return surface
	})
}

func latencyGauge(running func() bool, size float32) {
	rotation := ui.NewAnimated(0, navMotion)
	ui.Watch(running, func(active, _ bool) {
		if active {
			rotation.Play([]ui.Keyframe{{Value: 0}, {At: time.Second, Value: 360, Ease: ui.Linear}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		} else if rotation.Peek() > 180 {
			rotation.Set(360)
		} else {
			rotation.Set(0)
		}
	})
	symbol("circle-gauge", size).Style(ui.LivePose(ui.AnimatedPose{Rotate: rotation}))
}

// Keep the idle icon or reading in the layout while the gauge fades over it.
func latencyOverlay(idle ui.Element, running func() bool, size float32) {
	showGauge := func() float32 {
		if running() {
			return 1
		}
		return 0
	}
	fade := ui.Animate(&ui.Transition{Opacity: true, Animation: navMotion})
	idle.Style(s.Opacity(func() float32 { return 1 - showGauge() }), fade)
	ui.Box().PassThrough(true).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Align(s.Center), s.Justify(s.Center), s.Opacity(showGauge), fade,
	).Children(func() { latencyGauge(running, size) })
}

func (a *workspace) nodeLatencyChip(pal *palette, group string, member proxy.Member) ui.Element {
	node := string(member)
	tests := a.latencyTests
	reading := tests.reading(member)
	type latency struct {
		label string
		tone  latencyTone
	}
	value := ui.NewMemo(func() latency {
		state := a.data.Get()
		if state == nil {
			return latency{}
		}
		label, tone := nodeLatencyLabel(state.Proxies[node])
		if result := reading.Get(); result != nil && result.Exit == state.ExitNode(node) {
			label, tone = measuredLatencyLabel(result.Delay)
		}
		return latency{a.tr(label), tone}
	})
	source := probeSource{group: group, member: member}
	running := func() bool { return tests.measuring(source) }
	h := max(18, fontPx(18))
	return ui.ButtonBase().Key(fmt.Sprintf("measure-%q-%q", group, member)).
		Label(func() string { return value.Get().label + " · " + node }).Tooltip(a.tr("测试")+" · "+node).
		Style(s.Height(h), s.Radius(h/2), s.MinWidth(max(42, fontPx(42))), s.Padding(0, 6), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tone := value.Get().tone
				color := pal.latencyColor(tone)
				measuring := running()
				if measuring {
					color = pal.accent
				}
				fill := pal.badgeFill(color)
				if !measuring && tone == latencyPing {
					fill = pal.nodePing
				}
				return s.Of(
					s.TextColor(color), s.Background(fill),
					s.Hover(s.Background(pal.panel.Mix(color, .16))),
					s.Pressed(s.Background(pal.panel.Mix(color, .22))),
				)
			}), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
		).Children(func() {
		label := ui.Text(func() string { return value.Get().label }).
			ContentTransition(ui.ContentTransition{Numeric: true, Animation: navMotion}).Style(
			s.FontSize(fontPx(10.5)), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true))
		latencyOverlay(label, running, max(12, fontPx(12)))
	}).OnClick(func() { a.measure(source, []proxy.Member{member}) })
}

func (a *workspace) switchNode(group, node string) {
	profileID := a.local.Peek().ProfileID
	local := !a.remote.Peek() && profileID != ""
	a.operation("切换节点", func(ctx context.Context, c *controller.Client) error {
		return c.SelectProxy(ctx, group, node)
	}, func(next *proxy.Snapshot) (completion, error) {
		if next.Proxies[group].Now != node {
			return nil, nil
		}
		var err error
		if local {
			err = a.db.SaveSelection(profileID, selectionKey(profileID, group), selectionKey(profileID, node))
		}
		return func() { a.group.Set(group) }, err
	})
}
