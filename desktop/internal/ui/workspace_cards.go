// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
)

const (
	workspaceCardRadius = 24
	workspaceCardGap    = 12
	workspaceSectionGap = 24
)

// workspaceCard is the filled Lobe Block used for page sections, matching
// the settings cards' surface.
func workspaceCard(pal *palette) ui.Element {
	return layout.Block(appCtx, layout.BlockProps{Variant: layout.BlockFilled}).
		Radius(workspaceCardRadius).MinWidth(0).Padding(16).Gap(workspaceCardGap)
}

// surfaceCard is the outlined white Block for editors and previews.
func surfaceCard(pal *palette) ui.Element {
	return layout.Block(appCtx, layout.BlockProps{Variant: layout.BlockOutlined}).
		Radius(workspaceCardRadius).MinWidth(0).Padding(16).Gap(workspaceCardGap)
}

func workspaceTitle(pal *palette, title string) ui.Element {
	return display.Text(appCtx, title, display.TextProps{Strong: true, FontSize: fontPx(19)}).MinWidth(0)
}

func workspaceRows(pal *palette, title string, rows func()) {
	card := func() {
		layout.Block(appCtx, layout.BlockProps{Variant: layout.BlockFilled}).Radius(workspaceCardRadius).Padding(4, 16).Gap(0).Children(func() {
			withGroupRows(rows)
		})
	}
	if title == "" {
		card()
		return
	}
	ui.Column(appCtx).Gap(8).Children(func() {
		workspaceTitle(pal, title).Padding(0, 4)
		card()
	})
}

func workspaceRule(pal *palette) ui.Element {
	return layout.Divider(appCtx, layout.DividerProps{})
}
