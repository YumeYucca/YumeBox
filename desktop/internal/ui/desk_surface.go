// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toolbarAction(pal *palette, key, icon, label string) ui.Element {
	return toolbarControl(pal, key, label).Children(func() { symbol(icon, 16) })
}

func toolbarControl(pal *palette, key, label string) ui.Element {
	return roundButton(pal, key, label).Style(
		s.Width(toolbarH), s.Height(toolbarH), s.Radius(toolbarH/2), s.NoShrink(true),
		s.Background(pal.chip),
	)
}
