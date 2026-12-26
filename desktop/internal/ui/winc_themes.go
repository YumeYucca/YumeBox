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

import "github.com/YumeYucca/YumeBox/desktop/internal/dashboard"

var (
	lightPalette = desktopPalette(false)
	darkPalette  = desktopPalette(true)
)

func desktopPalette(dark bool) palette {
	p := dashboard.Colors(dark)
	return palette{
		dark:           p.Dark,
		frame:          p.Frame,
		card:           p.Card,
		cardBorder:     p.CardBorder,
		panel:          p.Panel,
		group:          p.Group,
		stripe:         p.Stripe,
		divider:        p.Divider,
		node:           p.Node,
		nodeHover:      p.NodeHover,
		nodePressed:    p.NodePressed,
		nodePing:       p.NodePing,
		nodePingText:   p.NodePingText,
		text:           p.Text,
		textMuted:      p.TextMuted,
		textFaint:      p.TextFaint,
		rowHover:       p.RowHover,
		rowPressed:     p.RowPressed,
		rowSelected:    p.RowSelected,
		selectionEnd:   p.SelectionEnd,
		control:        p.Control,
		controlHover:   p.ControlHover,
		controlPressed: p.ControlPressed,
		borderHover:    p.BorderHover,
		switchOff:      p.SwitchOff,
		track:          p.Track,
		trackHover:     p.TrackHover,
		trackPressed:   p.TrackPressed,
		trackMuted:     p.TrackMuted,
		tabFill:        p.TabFill,
		tabText:        p.TabText,
		toolIcon:       p.ToolIcon,
		toolActive:     p.ToolActive,
		accent:         p.Accent,
		accentFill:     p.AccentFill,
		accentHover:    p.AccentHover,
		accentPressed:  p.AccentPressed,
		onAccent:       p.OnAccent,
		info:           p.Info,
		danger:         p.Danger,
		attention:      p.Attention,
		success:        p.Success,
		overlay:        p.Overlay,
		popover:        p.Popover,
		cardShadow:     p.CardShadow,
		floatShadow:    p.FloatShadow,
	}
}
