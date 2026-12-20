// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func greeting(now time.Time) string {
	switch h := now.Hour(); {
	case h >= 5 && h < 12:
		return "Good morning"
	case h >= 12 && h < 18:
		return "Good afternoon"
	case h >= 18:
		return "Good evening"
	default:
		return "Good night"
	}
}

func (a *workspace) home(pal *palette, cfg model.Settings) {
	a.overview(pal, cfg)
}

func (a *workspace) launchButton(pal *palette) {
	label := a.launchLabel()
	name := "play"
	if label == "停止代理" || label == "断开远端" || label == "取消" {
		name = "square"
	}
	if label == "导入配置" {
		name = "plus"
	}
	btn := ui.ButtonBase().Key("launch").Label(a.tr(label)).Style(s.Height(52), s.MinWidth(166), s.Padding(0, 22), s.Radius(26), s.Gap(10), s.Align(s.Center))
	btn.Style(
		s.Background(pal.accentFill), s.TextColor(s.Hex("#ffffff")),
		s.Shadow(s.BoxShadow{X: 0, Y: 5, Blur: 15, Color: pal.accent.Alpha(.24)}),
		s.Hover(s.Background(pal.accentFill.Mix(s.Hex("#ffffff"), 0.08))),
	)
	btn.Children(func() {
		symbol(name, 20)
		ui.Text(a.tr(label)).Style(s.FontWeight(700), s.FontSize(fontPx(16)))
	})
	btn.OnClick(func() {
		a.toggle()
	})
}

func (a *workspace) launchLabel() string {
	if a.busy.Get() || !a.restartAt.IsZero() {
		return "取消"
	}
	if a.remote.Get() {
		return "断开远端"
	}
	if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
		return "停止代理"
	}
	if a.library.Get().Active == "" {
		return "导入配置"
	}
	return "启动代理"
}
