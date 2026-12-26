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
	"maps"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) proxyToolbar(pal *palette, layout ui.Reader[dashboardLayout]) {
	offline := ui.NewMemo(func() bool { return a.data.Get() == nil })
	ui.Show(func() bool { return offline.Get() && !a.remote.Get() && !a.running(remoteTask) }, func() {
		ui.Spacer()
		a.powerButton(pal, layout, false)
	})
	ui.Show(func() bool { return !offline.Get() }, func() {
		a.proxyControls(pal, func() float32 { return layout.Get().tools })
	})
}

func (a *workspace) proxyControls(pal *palette, width func() float32) {
	const gap = 8
	hint := a.tr("搜索代理组或节点")
	ui.Spacer()
	ui.Row().Key("proxy-toolbar").Style(s.NoShrink(true), s.Gap(gap), s.Align(s.Center)).Children(func() {
		a.toolbarSearch(pal, "proxy-search", a.search, hint, func() float32 {
			return min(280, width()-3*(toolbarH+gap))
		})
		grid := ui.NewMemo(a.proxyGrid)
		large := ui.NewMemoFunc(func() []string {
			state := a.data.Get()
			if state == nil {
				return nil
			}
			term, limit := strings.TrimSpace(a.search.Get()), grid.Get().limit
			var groups []string
			for _, name := range state.Groups {
				if len(panel.Members(state, name, term, "原始顺序")) > limit {
					groups = append(groups, name)
				}
			}
			return groups
		}, slices.Equal)
		ui.Dynamic(func() { a.proxyExpandAction(pal, large.Get()) })
		a.proxyDisplayOptions(pal)
		toolbarControl(pal, "test-all", a.tr("全部测速")).Children(func() {
			latencyOverlay(symbol("zap", 16), func() bool {
				return a.data.Get() != nil && a.latencyTests.sources.Has(probeSource{})
			}, 16)
		}).Disabled(func() bool { snap := a.data.Get(); return snap == nil || len(snap.Groups) == 0 }).OnClick(func() {
			if snap := a.data.Peek(); snap != nil {
				a.measureAll(snap)
			}
		})
	})
}

func (a *workspace) proxyExpandAction(pal *palette, large []string) {
	if len(large) == 0 {
		return
	}
	term := strings.TrimSpace(a.search.Get())
	choices := a.proxyChoices(term)
	current := choices.Get()
	anyExpanded := slices.ContainsFunc(large, func(name string) bool {
		return proxyExpanded(current, name, term != "")
	})
	icon, label := "updown", "全部展开"
	if anyExpanded {
		icon, label = "downup", "全部精简"
	}
	toolbarAction(pal, "proxy-expand", icon, a.tr(label)).Style(s.When(anyExpanded, s.TextColor(pal.toolActive))).OnClick(func() {
		next := maps.Clone(choices.Peek())
		for _, name := range large {
			next[name] = !anyExpanded
		}
		choices.Set(next)
		a.scrolls.forPage("代理").ScrollTo(0, 0, pageMotion)
	})
}

func (a *workspace) proxyDisplayOptions(pal *palette) {
	options := toolbarAction(pal, "proxy-options", "settings-2", a.tr("显示选项"))
	actionMenu(options, pal, s.End, 205, func(m *ui.MenuParts) {
		if a.browser != nil {
			hide := a.browser.hideTimeout
			menuRow(m.Item().OnClick(func() { hide.Set(!hide.Peek()) }), "隐藏超时", hide.Peek(), pal)
			workspaceRule(pal)
		}
		for i, part := range []struct {
			value  *Signal[string]
			labels []string
		}{
			{a.order, []string{"原始顺序", "按名称", "按延迟"}},
			{a.layout, []string{"卡片", "列表"}},
		} {
			if i > 0 {
				workspaceRule(pal)
			}
			for _, option := range part.labels {
				b := m.RadioItem(part.value, option).Key("proxy-opt-" + option)
				menuRow(b, a.tr(option), part.value.Peek() == option, pal)
			}
		}
	})
}

func proxyGroupBar() ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Height(max(56, fontPx(42))), s.NoShrink(true), s.Align(s.Center), s.Gap(4))
}

func proxyGroupHeading(pal *palette, title string, glyph func()) ui.Element {
	return ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(0, 8, 0, 5),
		s.Align(s.Center), s.Gap(10), s.TextColor(pal.text)).Children(func() {
		glyph()
		ui.Text(title).Style(s.FontSize(fontPx(15.5)), s.FontWeight(600), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
	})
}

func (a *workspace) proxyGroupHeader(pal *palette, group proxy.Node, row proxyRow, toggle func()) {
	name := row.section.name
	title := proxyGroupLabel(name)

	proxyGroupBar().Children(func() {
		header := proxyGroupHeading(pal, title, func() { groupGlyph(pal, name, group, 22) })
		if row.section.reveal != nil {
			header.Key("proxy-group-" + name).Label(title).Focusable().Role(ui.RoleButton).Expanded(row.open).
				Style(s.Hover(s.TextColor(pal.accent))).OnClick(toggle)
		}
		tests := a.latencyTests
		source := probeSource{group: name}
		roundButton(pal, "measure-group-"+name, a.tr("本组测速")).Label(a.tr("本组测速")+" · "+name).Style(s.Width(32), s.Height(32), s.Radius(16), s.NoShrink(true)).
			Disabled(len(group.All) == 0).Children(func() {
			latencyOverlay(symbol("zap", 16), func() bool { return tests.sources.Has(source) }, 16)
		}).OnClick(func() { a.measure(source, group.All) })
	})
}

func (a *workspace) proxyGroupType(kind string) string {
	switch strings.ToLower(kind) {
	case "selector":
		return a.tr("选择组")
	case "urltest", "url-test":
		return a.tr("自动组")
	}
	return nodeTypeDisplayName(kind)
}

func (a *workspace) measureAll(state *proxy.Snapshot) {
	var names []proxy.Member
	for _, key := range state.Groups {
		names = append(names, state.Proxies[key].All...)
	}
	a.measure(probeSource{}, names)
}
