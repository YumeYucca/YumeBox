// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (pal *palette) toolButton() s.Attr {
	return s.Of(
		s.Background(pal.track), s.TextColor(pal.toolIcon),
		s.Hover(s.Background(pal.trackHover)),
		s.Pressed(s.Background(pal.trackPressed)),
		s.Disabled(s.Background(pal.track), s.TextColor(pal.textFaint)),
	)
}

func toolbarAction(pal *palette, key, icon, label string) ui.Element {
	return toolbarControl(pal, key, label).Children(func() { symbol(icon, 16) })
}

func toolbarControl(pal *palette, key, label string) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(toolbarH), s.Height(toolbarH), s.Radius(toolbarH/2), pal.toolButton(),
	)
}
