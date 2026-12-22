// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	workspaceCardRadius = 24
	workspaceCardGap    = 12
	workspaceSectionGap = 24
	paneGap             = 8
	paneBorder          = 1
	paneInset           = paneGap + paneBorder
)

func workspaceCard(pal *palette) ui.Element {
	return ui.Column().Style(
		s.Background(pal.chip), s.Radius(workspaceCardRadius), s.MinWidth(0),
		s.Padding(16), s.Gap(workspaceCardGap),
	)
}

func surfaceCard(pal *palette) ui.Element {
	return ui.Column().Style(
		s.Background(pal.card), s.BorderWidth(1), s.BorderColor(pal.cardBorder),
		s.Radius(workspaceCardRadius), s.MinWidth(0), s.Padding(16), s.Gap(workspaceCardGap),
	)
}

func workspaceTitle(pal *palette, title string) ui.Element {
	return ui.Text(title).Style(s.FontSize(fontPx(19)), s.FontWeight(650), s.TextColor(pal.text), s.MinWidth(0))
}

func workspaceRows(pal *palette, title string, rows func()) {
	card := func() {
		ui.Column().Style(
			s.Background(pal.chip), s.Radius(workspaceCardRadius), s.Padding(4, 16),
		).Children(func() { withGroupRows(rows) })
	}
	if title == "" {
		card()
		return
	}
	ui.Column().Style(s.Gap(8)).Children(func() {
		workspaceTitle(pal, title).Style(s.Padding(0, 4))
		card()
	})
}

func workspaceRule(pal *palette) ui.Element {
	return ui.Divider().Style(s.Background(pal.divider))
}

func groupedRow(pal *palette, key string, text, control func()) {
	groupRows++
	if groupRows > 1 {
		ui.Divider().Style(s.Background(pal.divider))
	}
	ui.Row().Key(key).Style(s.Padding(12, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(text)
		if control != nil {
			ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(control)
		}
	})
}

func scrollArea(key string, content func()) ui.Element {
	return ui.ScrollView().Key(key).Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, pageInset, pageInset, pageInset)).Children(content)
	})
}

// Both windows keep one continuous outline around the title bar and body.
// Clip scrolling content and inspectors inside it, never over the border.
func windowPane(pal *palette) ui.Element {
	return ui.Column().Style(
		s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Margin(paneGap, paneGap, paneGap, 0),
		s.Background(pal.card), s.BorderWidth(paneBorder), s.BorderColor(pal.cardBorder),
		s.Radius(workspaceCardRadius), s.Overflow(s.Clip),
	)
}
