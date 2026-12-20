// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox/resources"

	"github.com/egoist/mygo/ui"
)

// glyph returns one of the Framework7/Lucide/Octicons icons bundled with the
// app, named as in Kero: "f7-gear-alt", "lucide-check".
func glyph(name string) *ui.SVG {
	raw, err := resources.Files.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic("ui: no icon " + name)
	}
	return ui.MustParseSVG(raw)
}

// statusIcon draws one of the app's own status glyphs on a 16-unit grid.
func statusIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	sidebarIcon      = glyph("f7-sidebar-left")
	sidebarRightIcon = glyph("f7-sidebar-right")
	plusIcon         = glyph("f7-plus")
	chevronIcon      = glyph("f7-chevron-right")
	chevronLeftIcon  = glyph("f7-chevron-left")
	chevronUpIcon    = glyph("f7-chevron-up")
	chevronDownIcon  = glyph("f7-chevron-down")
	folderIcon       = glyph("f7-folder")
	searchIcon       = glyph("f7-search")
	gearIcon         = glyph("f7-gear-alt")
	closeIcon        = glyph("f7-xmark")
	reloadIcon       = glyph("f7-arrow-clockwise")
	copyIcon         = glyph("f7-doc-on-doc")
	editIcon         = glyph("f7-pencil")
	globeIcon        = glyph("f7-globe")
	minimizeIcon     = statusIcon(`<path d="M3.5 8h9"/>`)
	maximizeIcon     = statusIcon(`<rect x="3.5" y="3.5" width="9" height="9" rx="1.5"/>`)
	restoreIcon      = statusIcon(`<rect x="3.5" y="5.5" width="7" height="7" rx="1.2"/><path d="M5.5 3.5h5.5a1.5 1.5 0 0 1 1.5 1.5v5.5"/>`)
)
