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

import "github.com/YumeYucca/YumeBox/desktop/internal/panel"

func (a *workspace) panelStyle(p *palette) panel.Style {
	return panel.Style{
		Text: p.text, Muted: p.textMuted, Accent: p.accent, Info: p.info,
		Success: p.success, Warning: p.attention, Danger: p.danger,
		Px: fontPx, Tr: a.tr,
	}
}
