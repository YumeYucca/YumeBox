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

package pages

import (
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	s "github.com/egoist/mygo/style"
)

var browserStyle = panel.Style{
	Text: s.Palette.Text, Muted: s.Palette.TextMuted, Accent: s.Palette.Accent, Info: s.Palette.Accent,
	Success: s.Palette.Success, Warning: s.Palette.Warning, Danger: s.Palette.Danger,
	Px: func(v float32) float32 { return v }, Tr: func(v string) string { return v },
}
