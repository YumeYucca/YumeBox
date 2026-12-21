// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/internal/proxy"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var routingModes = [...]struct{ id, key string }{
	{"rule", "规则"},
	{"global", "全局"},
	{"direct", "直连"},
}

func (a *workspace) routingControl(key, title string) {
	state := a.data.Get()
	if state == nil {
		return
	}
	for i, mode := range routingModes {
		if !strings.EqualFold(mode.id, state.Mode) {
			continue
		}
		selected := i
		labels := make([]string, len(routingModes))
		for j, option := range routingModes {
			labels[j] = a.tr(option.key)
		}
		control := action.Segmented(appCtx.Key(key), &selected, labels, action.SegmentedProps{Size: theme.Small})
		control.Label(a.tr(title)).Disabled(a.busy.Get()).Shrink(0)
		if selected != i && !a.busy.Get() {
			a.mode(routingModes[selected].id)
		}
		break
	}
}

func (a *workspace) proxyToolbar(pal *palette) {
	state := a.data.Get()
	if state == nil {
		return
	}
	a.routingControl("proxy-routing", "运行模式")
	if len(state.Groups) == 0 {
		return
	}
	if roundAction(pal, "test-all", "zap", a.tr("全部测速")).Disabled(a.busy.Get()).Clicked() {
		a.measureAll(state)
	}
	if roundAction(pal, "group-refresh", "redo-dot", a.tr("刷新")).Disabled(a.busy.Get()).Clicked() {
		a.operation("刷新", nil)
	}
}

func groupGlyph(card ui.Element, name, kind string) {
	// Resolve names once per card. Rendering a group must not fetch remote icons.
	icon := ui.Local(card, struct{ name, kind string }{name, kind}, func() string {
		path := matchGroupIconPath(name)
		if path == "" {
			path = fallbackGroupIconPath(kind)
		}
		return path
	})
	tk := theme.TokensOf(appCtx)
	glyph, color := "arrow-down-up", tk.Info
	switch *icon {
	case "ChatGPT.svg", "Gemini.svg", "AI.svg", "Claude.svg", "DeepSeek.svg":
		glyph, color = "sparkles", tk.Success
	case "Telegram.svg", "Airport.svg":
		glyph = "plane-takeoff"
	case "YouTube.svg", "Netflix.svg", "Streaming.svg", "ForeignMedia.svg", "DomesticMedia.svg", "Disney.svg":
		glyph, color = "play", tk.Error
	case "Speedtest.svg", "Auto.svg", "Available.svg":
		glyph, color = "activity", tk.Success
	case "Game.svg", "Steam.svg", "Xbox.svg":
		glyph, color = "gamepad", tk.Purple
	case "AdBlock.svg", "Reject.svg":
		glyph, color = "shield", tk.Warning
	case "Google.svg", "Direct.svg":
		glyph = "globe"
	case "Server.svg", "Microsoft.svg":
		glyph, color = "server-cog", tk.Purple
	default:
		flag := ui.Local(card, name, func() string { return extractFlaggedName(name).code })
		if *flag != "" {
			ui.Image(appCtx, flagSVG(*flag)).Width(28).Height(28).Shrink(0)
			return
		}
	}
	symbol(glyph, 27).TextColor(color)
}

func (a *workspace) delayBadge(pal *palette, node proxy.Node) {
	label, tone := nodeLatencyLabel(node)
	if tone == latencyPing {
		label = "—"
	}
	color := latencyColor(pal, tone)
	ui.Text(appCtx, a.tr(label)).FontSize(fontPx(12)).FontWeight(600).FontFeatures("tnum").SingleLine().
		Shrink(0).Padding(2, 6).Radius(5).TextColor(color).Background(color.Alpha(.14))
}
