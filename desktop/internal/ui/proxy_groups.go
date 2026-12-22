// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox/internal/proxy"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) proxyToolbar(pal *palette, width func() float32) {
	ui.Spacer()
	offline := ui.NewMemo(func() bool { return a.data.Get() == nil && !a.remote.Get() })
	ui.Show(offline.Get, func() { ui.Dynamic(func() { a.powerButton(pal) }) })
	ui.Show(func() bool { return !offline.Get() }, func() {
		a.proxyControls(pal, width)
	})
}

func (a *workspace) proxyControls(pal *palette, width func() float32) {
	ui.Row().Key("proxy-toolbar").Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		compact := ui.NewMemo(func() bool { return width() < 286 })
		ui.Dynamic(func() {
			if compact.Get() {
				a.searchPopover(pal, a.search, a.tr("搜索节点"))
				return
			}
			field := a.searchInput(pal, "proxy-search", a.search, a.tr("搜索节点"), func() float32 { return min(280, width()-146) }, deskButton, nil)
			ui.Shortcut(ui.Cmd, ui.KeyF, func() { field.Focus() })
		})
		options := a.deskAction(pal, "proxy-options", "settings-2", "显示选项")
		actionMenu(options, pal, s.End, 205, func(m *ui.MenuParts) {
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
		a.deskAction(pal, "test-all", "zap", "全部测速").Disabled(func() bool { snap := a.data.Get(); return snap == nil || len(snap.Groups) == 0 || a.busy.Get() }).OnClick(func() {
			if snap := a.data.Peek(); snap != nil {
				a.measureAll(snap)
			}
		})
		a.deskAction(pal, "group-refresh", "redo-dot", "刷新").Disabled(func() bool { _ = a.inspectionRev.Get(); return a.client == nil || a.busy.Get() }).OnClick(func() { a.operation("刷新", nil) })
	})
}

func (a *workspace) measureAll(state *proxy.Snapshot) {
	var names []proxy.Member
	for _, key := range state.Groups {
		names = append(names, state.Proxies[key].All...)
	}
	a.measure(names)
}

func groupGlyph(pal *palette, name, kind string) {
	path := matchGroupIconPath(name)
	if path == "" {
		path = fallbackGroupIconPath(kind)
	}
	glyph := "arrow-down-up"
	switch path {
	case "ChatGPT.svg", "Gemini.svg", "AI.svg", "Claude.svg", "DeepSeek.svg":
		glyph = "sparkles"
	case "Telegram.svg", "Airport.svg":
		glyph = "plane-takeoff"
	case "YouTube.svg", "Netflix.svg", "Streaming.svg", "ForeignMedia.svg", "DomesticMedia.svg", "Disney.svg":
		glyph = "play"
	case "Speedtest.svg", "Auto.svg", "Available.svg":
		glyph = "activity"
	case "Game.svg", "Steam.svg", "Xbox.svg":
		glyph = "gamepad"
	case "AdBlock.svg", "Reject.svg":
		glyph = "shield"
	case "Google.svg", "Direct.svg":
		glyph = "globe"
	case "Server.svg", "Microsoft.svg":
		glyph = "server-cog"
	}
	symbol(glyph, 17).Style(s.TextColor(pal.text))
}
