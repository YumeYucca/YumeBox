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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (pal *palette) toolButton() s.Attr {
	return s.Of(
		s.Background(pal.track), s.TextColor(pal.toolIcon),
		s.Hover(s.Background(pal.trackHover)),
		s.Pressed(s.Background(pal.trackPressed)),
		s.Disabled(s.Background(pal.track), s.TextColor(pal.textFaint)),
	)
}

func toolbarAction(pal *palette, key, icon, label string) ui.Element {
	return toolbarControl(pal, key, label).Children(func() { symbol(icon, 16) })
}

func toolbarControl(pal *palette, key, label string) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(toolbarH), s.Height(toolbarH), s.Radius(toolbarH/2), pal.toolButton(),
	)
}
