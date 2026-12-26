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

package dashboard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

func Document(text, filename string) *editor.State {
	buf := editor.NewBuffer(text)
	buf.SetLanguage(editor.LanguageFor(filename))
	return &editor.State{Buffer: buf, NoScrollbars: true}
}

func CodeView(pal *Palette, doc *editor.State) {
	doc.Font.Size = fontPx(13)
	doc.Theme = &editor.Theme{Background: pal.Card, LineNumber: pal.TextFaint, Cursor: pal.Accent}
	editor.View(doc).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).AutoFocus()
}
