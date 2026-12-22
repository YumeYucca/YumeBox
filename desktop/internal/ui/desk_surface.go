// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const deskButton = 36

func toolbarAction(pal *palette, key, icon, label string) ui.Element {
	return roundAction(pal, key, icon, label).Style(
		s.Width(toolbarH), s.Height(toolbarH), s.Radius(toolbarH/2), s.NoShrink(true),
		s.Background(pal.chip), s.Disabled(s.Opacity(.5)),
	)
}

// The material is reserved for controls. Respect the user's opaque setting.
func (a *workspace) deskAction(pal *palette, key, icon, title string) ui.Element {
	btn := roundAction(pal, key, icon, a.tr(title)).Style(
		s.Width(deskButton), s.Height(deskButton), s.NoShrink(true), s.Radius(deskButton/2),
		s.TextColor(pal.text), s.Background(pal.chip.Alpha(.88)), s.Disabled(s.Opacity(.52)),
		s.Hover(s.Background(pal.chip.Mix(pal.text, .055))), s.Pressed(s.Background(pal.chip.Mix(pal.text, .13))),
	)
	if a.cfg.Peek().Material != "none" {
		btn.Material(glass.Glass{Interactive: true, Tint: pal.chip.Alpha(.83)})
	}
	return btn
}
