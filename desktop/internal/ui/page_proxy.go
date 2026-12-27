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
	"maps"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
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
					if a.browser != nil {
						a.data.Set(next)
					}
					return
				}
				a.startProbes(t)
			})
		})
	}
}

const (
	proxyMinWidth = 180
	proxyMaxWidth = 244
)

type proxyGrid struct {
	columns, limit       int
	list, split, compact bool
	margin, inset, gap   float32
}

func browserColumnsFit(width float32) bool {
	// Each pane must fit two proxy cards, their gap and the panel insets.
	card := max(proxyMinWidth, fontPx(proxyMinWidth))
	return width >= 3*pageInset+2*(2*card+workspaceCardGap+2*16)
}

func (a *workspace) proxyGrid(groupCount int) proxyGrid {
	width := a.paneWidth()
	grid := proxyGrid{margin: pageInset, inset: 16, gap: workspaceCardGap, list: a.layout.Get() == "列表"}
	minWidth := max(proxyMinWidth, fontPx(proxyMinWidth))
	maxColumns := 5
	if a.browser != nil {
		// The browser frame and its border already take up paneInset on each side.
		if width < 560 {
			grid.compact = true
			grid.margin, grid.inset, grid.gap = 12-paneInset, 8, 8
			minWidth, maxColumns = 128, 2
		} else if groupCount > 1 && browserColumnsFit(width) {
			// The two lists share a gutter. Each must fit at least two cards.
			grid.split = true
			width = (width - 3*pageInset) / 2
			grid.margin = 0
		}
	}
	if grid.list {
		grid.columns, grid.limit = 1, 2
	} else {
		width -= 2 * (grid.margin + grid.inset)
		grid.columns = min(maxColumns, max(1, int((width+grid.gap)/(minWidth+grid.gap))))
		grid.limit = grid.columns
	}
	return grid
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

// Spread the creation of newly visible rows over the existing transition.
// A steep initial curve can mount several rows in the same frame.
var proxyRevealMotion = ui.Animation{Duration: pageMotion.Duration, Ease: ui.CubicBezier(.24, 0, .5, 1)}

func (a *workspace) proxySections(state *proxy.Snapshot, term, order string) []*proxySection {
	var readings *proxy.Snapshot
	if a.browser != nil && a.browser.hideTimeout.Get() {
		readings = a.data.Get()
	}
	groups := make([]*proxySection, 0, len(state.Groups))
	for _, name := range state.Groups {
		members := panel.Members(state, name, term, order)
		if len(members) == 0 && term != "" && !containsFold(name, term) {
			continue
		}
		if readings != nil {
			members = slices.DeleteFunc(slices.Clone(members), func(n proxy.Member) bool {
				node := readings.Proxies[string(n)]
				return len(node.History) > 0 && node.Delay() == 0
			})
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
	screenRows := 1 + int(ui.Untrack(func() float32 { return ui.Current().Size().Get().Height })/(height+grid.gap))
	for _, group := range groups {
		group.reveal, group.animatedRows = nil, 0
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
		}, proxyRevealMotion)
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

func (group *proxySection) revealedHeight(grid proxyGrid, offset int, height float32) float32 {
	inset := grid.gap
	if offset+1 == group.animatedRows {
		inset = grid.inset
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
	inset := grid.gap
	if row.first == 0 {
		top, before = workspaceCardRadius, pageInset
		if grid.compact {
			before = 12
		}
	}
	if row.last {
		bottom, inset = workspaceCardRadius, grid.inset
	}
	if row.endOfList {
		after = pageInset
	}
	slice := ui.Column().Style(
		s.AlignSelf(s.Stretch), s.MinWidth(0), s.Margin(before, grid.margin, after, grid.margin),
		s.Radius(top, top, bottom, bottom),
	)
	base := cardSurface{fill: pal.group}
	group := row.section
	offset := (row.first - grid.limit) / grid.columns
	if !row.open || offset < -1 || offset >= group.animatedRows {
		return slice.Material(base).Style(s.Padding(0, grid.inset, inset, grid.inset))
	}
	slice.MaterialFunc(func() ui.Material {
		if group.reveal.Settled() {
			return base
		}
		// Only the next row can be short enough to share a corner.
		below := group.revealedHeight(grid, offset+1, height)
		if below >= height {
			return base
		}
		return proxyRevealSurface{cardSurface: base, below: below}
	})
	if offset == -1 {
		return slice.Style(s.Padding(func() s.Edges {
			gap := grid.inset - (grid.inset-grid.gap)*min(1, group.reveal.Get())
			return s.Pad(0, grid.inset, gap, grid.inset)
		}))
	}
	slice.Style(s.Padding(0, grid.inset), s.MinHeight(0), s.Height(func() float32 {
		if group.reveal.Settled() {
			return height + inset
		}
		return group.revealedHeight(grid, offset, height)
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

const proxyRightColumn = "proxy-browser-right"

func (a *workspace) resetProxyScroll(animation ...ui.Animation) {
	a.scrolls.forPage("代理").ScrollTo(0, 0, animation...)
	if right := a.scrolls[proxyRightColumn]; right != nil {
		right.ScrollTo(0, 0, animation...)
	}
}

func (a *workspace) proxies(pal *palette) {
	type filters struct{ term, order, layout string }
	ui.Watch(func() filters {
		return filters{a.search.Get(), a.order.Get(), a.layout.Get()}
	}, func(next, prev filters) {
		if next.term != prev.term {
			a.expandedResults.Set(map[string]bool{})
		}
		if prev != (filters{}) {
			a.resetProxyScroll()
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
		groups := a.proxySections(state, term, view.order)
		if len(groups) == 0 {
			a.emptyStateFill(pal, pal.card, "proxy-search", emptySceneSearch, a.tr("无结果"), "", func() ui.Element {
				return actionBtn("clear-node-search", a.tr("清空搜索"), pal).OnClick(func() { a.search.Set("") })
			})
			return
		}
		ui.DynamicOn(func() proxyGrid { return a.proxyGrid(len(groups)) }, func(layout proxyGrid) {
			if !layout.split {
				a.proxyColumn(pal, state, groups, term, layout, "代理")
				return
			}
			// Preserve reading order without coupling the heights of adjacent groups.
			var columns [2][]*proxySection
			for i, group := range groups {
				columns[i%2] = append(columns[i%2], group)
			}
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Padding(0, pageInset), s.Gap(pageInset), s.Align(s.Stretch)).Children(func() {
				a.proxyColumn(pal, state, columns[0], term, layout, "代理")
				a.proxyColumn(pal, state, columns[1], term, layout, proxyRightColumn)
			})
		})
	})
}

func (a *workspace) proxyColumn(pal *palette, state *proxy.Snapshot, groups []*proxySection, term string, layout proxyGrid, key string) {
	choices := a.proxyChoices(term)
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
	scrollViewport(a.scrolls.forPage(key), func() ui.Element {
		var list *ui.ListElement[proxyRow, rowKey]
		list = ui.List(func() []proxyRow {
			return layout.rows(groups)
		}, func(row proxyRow) rowKey {
			return rowKey{row.section.name, row.first}
		}, func(row proxyRow, item ui.ListRow) {
			group := row.section
			row.surface(pal, layout, height).Children(func() {
				if row.first == 0 {
					if a.browser == nil && group.reveal != nil {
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
						if a.browser == nil && next[group.name] {
							scrollAfterOpen = group
						}
						choices.Set(next)
					})
				}
				if len(group.members) == 0 {
					ui.Text(a.tr("暂无节点")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.Padding(4, 5))
					return
				}
				renderNodes := func() {
					ui.Row().Style(s.Width(s.Fill), s.Height(height), s.NoShrink(true), s.Gap(layout.gap), s.Align(s.Stretch), s.Justify(s.Center)).Children(func() {
						for col := range layout.columns {
							cell := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
							if !layout.list && a.browser == nil {
								cell.Style(s.MaxWidth(max(proxyMaxWidth, fontPx(proxyMaxWidth))))
							}
							if i := row.first + col; i < len(group.members) {
								cell.Children(func() { a.proxyNodeCard(pal, state, group.name, group.members[i], layout) })
							}
						}
					})
				}
				offset := (row.first - layout.limit) / layout.columns
				if row.open && offset >= 0 && offset < group.animatedRows {
					// The virtual list reserves a screen of zero-height rows
					// during expansion. Only mount cards as their row appears.
					ui.Show(func() bool { return group.reveal.Get() > float32(offset) }, renderNodes)
				} else {
					renderNodes()
				}
			})
		})
		list.EstimatedRowHeight(height + layout.gap)
		if key == proxyRightColumn {
			return list.Element.Key(proxyRightColumn)
		}
		return list.Element.Key("proxy-browser")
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

func (a *workspace) proxyNodeCard(pal *palette, state *proxy.Snapshot, group string, member proxy.Member, layout proxyGrid) {
	node := string(member)
	p := state.Proxies[node]
	var info displayPresentation
	var detail string
	if p.All == nil {
		info = proxyDisplayPresentation(node)
		detail = nodeTypeDisplayName(p.Type)
	} else {
		info.displayName = proxyGroupLabel(node)
		detail = a.proxyGroupType(p.Type)
	}
	card, chip := panel.NodeCard(a.panelStyle(pal), a.data, group, member, layout.list, info.displayName, func() string {
		if p.All != nil {
			if snap := a.data.Get(); snap != nil {
				if exit := snap.ExitNode(node); exit != "" {
					return detail + " → " + dashboard.ExtractName(exit).Name
				}
			}
		}
		return detail
	}, func() {
		if p.All == nil {
			ui.Image(flagSVG(info.countryCode)).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(pal.textMuted))
		} else {
			groupGlyph(pal, node, p, 18)
		}
	}, func() ui.Element {
		return a.nodeLatencyChip(pal, group, member)
	}, a.switchNode)
	if layout.compact {
		card.Style(s.Padding(0, 8))
	}
	dashboard.StyleNode(dashboard.Colors(pal.dark), card, chip, a.data, group, node)
}

func latencyOverlay(idle ui.Element, running func() bool, size float32) {
	dashboard.LatencyOverlay(idle, running, size)
}

func (a *workspace) nodeLatencyChip(pal *palette, group string, member proxy.Member) ui.Element {
	node := string(member)
	tests := a.latencyTests
	reading := tests.reading(member)

	value := ui.NewMemo(func() dashboard.Reading {
		state := a.data.Get()
		if state == nil {
			return dashboard.Reading{}
		}
		label, tone := nodeLatencyLabel(state.Proxies[node])
		if result := reading.Get(); result != nil && result.Exit == state.ExitNode(node) {
			label, tone = measuredLatencyLabel(result.Delay)
		}
		return dashboard.Reading{Label: a.tr(label), Tone: tone}
	})
	source := probeSource{group: group, member: member}
	running := func() bool { return tests.measuring(source) }
	chip := dashboard.LatencyChip(dashboard.Colors(pal.dark), group, member, a.tr("测试"), value, running, func() { a.measure(source, []proxy.Member{member}) })
	if a.browser != nil {
		chip.Label(a.tr("测速") + " · " + group + " / " + node)
	}
	return chip
}

func (a *workspace) switchNode(group, node string) {
	c := a.client
	if c == nil {
		return
	}
	profileID := a.local.Peek().ProfileID
	local := !a.remote.Peek() && profileID != "" && !a.local.Peek().SkipSelectionRestore
	a.run(snapshotTask, "切换节点", func(ctx context.Context) (completion, error) {
		confirmed, err := c.SelectProxyConfirmed(ctx, group, node)
		if err != nil {
			return nil, err
		}
		var next *proxy.Snapshot
		if !confirmed {
			next, err = c.Read(ctx)
			if err != nil {
				return nil, err
			}
			confirmed = next.Proxies[group].Now == node
		}
		if local && confirmed {
			err = a.db.SaveSelection(profileID, selectionKey(profileID, group), selectionKey(profileID, node))
		}
		return func() {
			if c != a.client {
				return
			}
			if next == nil {
				// Probes may have finished while the PUT was in flight.
				latest := a.data.Peek()
				if latest == nil || !slices.Contains(latest.Proxies[group].All, proxy.Member(node)) {
					return
				}
				updated := *latest
				updated.Proxies = maps.Clone(latest.Proxies)
				g := updated.Proxies[group]
				g.Now = node
				updated.Proxies[group] = g
				next = &updated
			}
			if confirmed {
				a.group.Set(group)
			}
			a.publish(next)
		}, err
	})
}
