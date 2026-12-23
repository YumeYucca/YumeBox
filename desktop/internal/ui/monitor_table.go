// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Inset rows and headers equally.
const tableInset = pageInset - 10

func tableRowStyle(pal *palette, r ui.ListRow) s.Attr {
	return s.Dynamic(func() s.Attr {
		if r.Selected() {
			return s.Of(pal.selectionFill(), s.TextColor(pal.text))
		}
		bg := s.Transparent
		if r.Index()%2 != 0 {
			bg = pal.stripe
		}
		return s.Of(s.Background(bg), s.TextColor(pal.text), s.Hover(s.Background(pal.rowHover)), s.Pressed(s.Background(pal.rowPressed)))
	})
}

// Keep a slot for the arrow even when another field is active.
func (a *workspace) sortButton(pal *palette, title string, numeric, active, descending bool) ui.Element {
	align, color := s.Start, pal.textMuted
	if numeric {
		align = s.End
	}
	if active {
		color = pal.text
	}
	b := ui.ButtonBase().Key("sort-"+title).Label(a.tr(title)).TooltipTruncated().Style(s.MinWidth(0), s.Height(s.Fill), s.Padding(0, 8), s.Gap(3), s.Align(s.Center), s.Justify(align), s.Radius(7), s.TextColor(color),
		s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)), s.Pressed(s.Background(pal.rowPressed)))
	b.Children(func() {
		arrow := func() {
			space := ui.Box().Style(s.Width(13), s.Height(13), s.NoShrink(true))
			if active {
				icon := chevronUpIcon
				if descending {
					icon = chevronDownIcon
				}
				space.Children(func() { ui.Icon(icon).Style(s.Width(13), s.Height(13)) })
			}
		}
		if numeric {
			arrow()
		}
		ui.Text(a.tr(title)).Style(s.FontSize(fontPx(12.5)), s.FontWeight(550), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
		if !numeric {
			arrow()
		}
	})
	return b
}
