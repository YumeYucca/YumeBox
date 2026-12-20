// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox/resources"

	"github.com/egoist/mygo/ui"
)

// glyph returns one of the Lucide icons bundled with the app.
func glyph(name string) *ui.SVG {
	raw, err := resources.Files.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic("ui: no icon " + name)
	}
	return ui.MustParseSVG(raw)
}

var (
	sidebarIcon      = glyph("lucide-panel-left")
	sidebarRightIcon = glyph("lucide-panel-right")
	plusIcon         = glyph("lucide-plus")
	chevronIcon      = glyph("lucide-chevron-right")
	chevronLeftIcon  = glyph("lucide-chevron-left")
	chevronUpIcon    = glyph("lucide-chevron-up")
	chevronDownIcon  = glyph("lucide-chevron-down")
	folderIcon       = glyph("lucide-folder")
	searchIcon       = glyph("lucide-search")
	gearIcon         = glyph("lucide-settings")
	closeIcon        = glyph("lucide-x")
	reloadIcon       = glyph("lucide-rotate-cw")
	copyIcon         = glyph("lucide-copy")
	editIcon         = glyph("lucide-pencil")
	globeIcon        = glyph("lucide-globe")
	minimizeIcon     = glyph("lucide-minus")
	maximizeIcon     = glyph("lucide-square")
	restoreIcon      = glyph("lucide-copy")
)
