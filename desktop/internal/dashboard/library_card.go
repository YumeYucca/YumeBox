// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package dashboard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func LibraryCardGrid(width func() float32, count int, render func(int)) {
	CardGrid(width, count, 160+fontPx(240), render)
}

func LibraryCard(pal *Palette, key, title, hint string, role ui.AccessRole, selected func() bool, open func(), details func()) ui.Element {
	card := ui.Column().Key(key).Style(
		s.Radius(24), s.MinWidth(0), s.Grow(1), s.Padding(12, 16, 16, 16), s.Gap(10),
	).Role(role).Label(title).Focusable().OnClick(open)
	card.MaterialFunc(func() ui.Material {
		surface := Surface{Fill: pal.Panel, Hover: pal.Panel.Mix(pal.Text, .04), Pressed: pal.RowSelected}
		if selected() {
			surface.Outline, surface.OutlinePx = pal.Text, 1
		}
		return surface
	})
	card.Children(func() {
		ui.Row().Style(s.MinHeight(32), s.PaddingRight(36), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(16)), s.FontWeight(650),
				s.TextColor(pal.Text), s.SingleLine(true), s.Ellipsis("…")).Tooltip(title + " · " + hint)
		})
		details()
	})
	return card
}

func LibraryCardSubtitle(pal *Palette, caption string) ui.Element {
	return ui.Text(caption).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(13)), s.TextColor(pal.TextMuted),
		s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
}

// Render the menu beside the card so its trigger never selects the card.
func LibraryCardMenu(pal *Palette, key string, tr func(string) string, items func(func(string, string) ui.Element)) {
	trigger := roundButton(pal, key, tr("更多")).Style(
		s.Position(s.Absolute), s.Top(10), s.Right(10), s.ZIndex(1), s.Width(36), s.Height(36), s.Radius(12),
	).Children(func() { Symbol("ellipsis", 20) })
	open := ui.NewSignal(false)
	trigger.Style(s.When(open, s.Background(pal.RowSelected)))
	menu := trigger.MenuBase(open)
	menu.Popup(func(panel ui.Element) {
		panel.Scrollbars(false).Style(s.Width(max(168, fontPx(156))), s.Padding(5), s.Radius(13), s.Gap(2), s.Background(pal.Popover), s.Shadow(
			s.BoxShadow{Spread: 1, Color: pal.CardBorder, Inset: true}, s.BoxShadow{Y: 1, Blur: 3, Color: pal.CardShadow},
			s.BoxShadow{Y: 8, Blur: 24, Color: pal.FloatShadow},
		))
		items(func(icon, title string) ui.Element {
			label := tr(title)
			return menu.Item().Label(label).Style(
				s.Height(max(34, fontPx(26))), s.NoShrink(true), s.Padding(0, 10, 0, 9), s.Gap(7), s.Align(s.Center), s.Justify(s.Start), s.Radius(8),
				s.Hover(s.Background(pal.RowHover)), s.Pressed(s.Background(pal.RowPressed)), s.TextColor(pal.Text), s.Focused(s.Background(pal.RowHover)), s.Disabled(s.TextColor(pal.TextFaint)),
			).Children(func() {
				Symbol(icon, 16)
				ui.Text(label).Style(s.FontSize(fontPx(13)), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6, EdgeMargin: 8})
}
