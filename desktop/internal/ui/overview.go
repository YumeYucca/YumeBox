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

const (
	homeSectionPadding = 14
	homeSectionGap     = 10
	homeDotPitch       = 9
	homeDotDiameter    = 5
)

func homeSectionHeader() ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.MinHeight(max(28, fontPx(20))), s.NoShrink(true), s.Align(s.Center), s.Gap(16))
}

func homeMetricStyle(pal *palette) s.Attr {
	return s.Of(s.FontSize(fontPx(15)), s.LineHeight(1.4), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true), s.TextColor(pal.text))
}

func homeSummaryStyle(pal *palette) s.Attr {
	return s.Of(s.FontSize(fontPx(14)), s.LineHeight(1.4), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true), s.TextColor(pal.textMuted))
}

func (a *workspace) overview(pal *palette, hero heroState) {
	inset := func() float32 {
		w := a.paneWidth()
		return max(pageInset, min(48, w*.043))
	}
	width := func() float32 { return a.paneWidth() - 2*inset() }
	compact := ui.NewMemo(func() bool { return width() < max(590, fontPx(620)) })
	pageScrollView("home", a.scrolls.forPage("home"), func() {
		ui.Column().Key("dashboard").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(func() s.Edges {
			return s.Pad(0, inset(), min(66, ui.Current().Size().Get().Height*.04), inset())
		})).Children(func() {
			a.homeHero(pal, width, compact, hero)
			workspaceRule(pal)
			a.homeServices(pal, width, compact)
			workspaceRule(pal)
			a.homeDashboard(pal, width)
		})
	})
}
