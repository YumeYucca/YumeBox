// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	engine "github.com/YumeYucca/YumeBox/internal/features/core"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) openAppearance() { a.openSettings("主题与首页") }

func (a *workspace) stateBadge(c *ui.Context, pal *palette) {
	dot := pal.textFaint
	if a.remote.Get() || a.local.Get().Phase == engine.Running {
		dot = pal.accent
	} else if a.local.Get().Phase == engine.Failed {
		dot = pal.danger
	}
	raised(ui.Row(c).Gap(6).Height(24).Padding(0, 9).Radius(12).Background(pal.chip).AlignItems(ui.Center), pal).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(dot)
		ui.Text(c, a.tr(a.status())).FontSize(12).FontWeight(500).TextColor(pal.text).SingleLine()
	})
}
