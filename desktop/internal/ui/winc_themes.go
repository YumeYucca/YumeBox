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

import s "github.com/egoist/mygo/style"

var (
	lightPalette = desktopPalette(false)
	darkPalette  = desktopPalette(true)
)

// Keep each pair together so a new surface or state has both appearances.
func desktopPalette(dark bool) palette {
	pair := func(light, night string) s.Color {
		if dark {
			return s.Hex(night)
		}
		return s.Hex(light)
	}
	return palette{
		dark:       dark,
		frame:      pair("#F7F7F7", "#2D2D31"),
		card:       pair("#FFFFFF", "#202024"),
		cardBorder: pair("#E6E6E6", "#3B3B3E"),
		panel:      pair("#F7F7F7", "#2D2D31"),
		group:      pair("#F7F7F7", "#2D2D31"),
		stripe:     pair("#F7F7F7", "#27272B"),
		divider:    pair("#00000012", "#FFFFFF0F"),

		node:         pair("#FFFFFF", "#3A3A3E"),
		nodeHover:    pair("#E9E9EB", "#3F3F43"),
		nodePressed:  pair("#E0E1E6", "#565659"),
		nodePing:     pair("#F0F0F3", "#3B3B40"),
		nodePingText: pair("#4E535A", "#BCBCC4"),

		text:         pair("#1C1C1C", "#F3F3F5"),
		textMuted:    pair("#575757", "#BCBCC4"),
		textFaint:    pair("#ADADAD", "#9C9CA6"),
		rowHover:     pair("#0000000B", "#FFFFFF0D"),
		rowPressed:   pair("#1C1C1C1A", "#F3F3F51A"),
		rowSelected:  pair("#E4E4E4", "#444447"),
		selectionEnd: pair("#EDEDED", "#38383D"),

		control:        pair("#FFFFFF", "#2C2C30"),
		controlHover:   pair("#F7F7F7", "#39393C"),
		controlPressed: pair("#EAEAEA", "#444447"),
		borderHover:    pair("#B8B8B8", "#656568"),
		switchOff:      pair("#8F8F8F", "#727272"),

		track:        pair("#F1F1F1", "#303033"),
		trackHover:   pair("#EAEAEA", "#39393C"),
		trackPressed: pair("#E4E4E4", "#444447"),
		trackMuted:   pair("#86868B", "#ADADB5"),
		tabFill:      pair("#FFFFFF", "#48484A"),
		tabText:      pair("#1D1D1F", "#F3F3F5"),
		toolIcon:     pair("#5C5C5E", "#BCBCC4"),
		toolActive:   pair("#30811E", "#69D4DE"),

		accent:        pair("#085AB2", "#80C0FF"),
		accentFill:    pair("#111111", "#F5F5F5"),
		accentHover:   pair("#2B2B2B", "#E3E3E3"),
		accentPressed: pair("#3C3C3C", "#D8D8D8"),
		onAccent:      pair("#FFFFFF", "#111111"),

		info:      pair("#0665C9", "#69B2FF"),
		danger:    pair("#AD1F2A", "#FF8079"),
		attention: pair("#C14C00", "#F5B454"),
		success:   pair("#00723E", "#69D4DE"),

		overlay:     pair("#00000014", "#00000066"),
		popover:     pair("#FCFCFC", "#2C2C30"),
		cardShadow:  pair("#00000024", "#00000059"),
		floatShadow: pair("#00000024", "#00000073"),
	}
}
