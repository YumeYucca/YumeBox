// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package ui

import (
	"github.com/YumeYucca/YumeBox/desktop/resources"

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
	sidebarRightIcon = glyph("lucide-panel-right")
	chevronLeftIcon  = glyph("lucide-chevron-left")
	chevronUpIcon    = glyph("lucide-chevron-up")
	chevronDownIcon  = glyph("lucide-chevron-down")
	folderIcon       = glyph("lucide-folder")
	searchIcon       = glyph("lucide-search")
	closeIcon        = glyph("lucide-x")
	reloadIcon       = glyph("lucide-rotate-cw")
	copyIcon         = glyph("lucide-copy")
	editIcon         = glyph("lucide-pencil")
	globeIcon        = glyph("lucide-globe")
	minimizeIcon     = glyph("lucide-minus")
	maximizeIcon     = glyph("lucide-square")
	restoreIcon      = copyIcon
)
