// SPDX-License-Identifier: AGPL-3.0-only

package ui

import "github.com/egoist/mygo/ui"

func (a *workspace) overview(pal *palette) {
	// The scroll area gives its children unbounded height. Size the artwork
	// against the viewport so wrapping controls cannot stretch it.
	viewport := contentColumn(1040).Grow(1).MinHeight(0)
	height := viewport.LayoutBounds().H
	if height == 0 {
		appCtx.Invalidate()
	}
	viewport.Children(func() {
		scrollArea("home", nil, func() {
			ui.Column(appCtx).Gap(workspaceCardGap).Children(func() {
				a.homeDashboard(pal, a.metrics.Get(), height)
			})
		}).Grow(1).MinHeight(0)
	})
}
