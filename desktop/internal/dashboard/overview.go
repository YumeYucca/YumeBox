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
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Home binds the shared dashboard to a native workspace or browser session.
// A nil Clock means the controller only provides cumulative byte counts.
type Home struct {
	Platform   string
	Tr         func(string) string
	PaneWidth  func() float32
	Route      func() Route
	Online     func() bool
	Source     func() Source
	Problem    func() string
	Configure  func()
	Clock      func() time.Time
	Data       ui.Reader[*proxy.Snapshot]
	Metrics    ui.Reader[*traffic.Metrics]
	LastChecks *ui.Signal[History]
	HomeDelay  *ui.Signal[*int]
	HideExit   *ui.Signal[bool]
	CheckRev   *ui.Signal[Revisions]
	NodeRev    *ui.Signal[int]
}

const (
	pageInset          = PageInset
	homeSectionPadding = 14
	homeSectionGap     = 10
)

func homeSectionHeader() ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.MinHeight(max(28, fontPx(20))), s.NoShrink(true), s.Align(s.Center), s.Gap(16))
}

func homeMetricStyle(pal *Palette) s.Attr {
	return s.Of(s.FontSize(fontPx(15)), s.LineHeight(1.4), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true), s.TextColor(pal.Text))
}

func homeSummaryStyle(pal *Palette) s.Attr {
	return s.Of(s.FontSize(fontPx(14)), s.LineHeight(1.4), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true), s.TextColor(pal.TextMuted))
}

func (a *Home) Mount(pal *Palette) func() {
	hero := a.newHeroState(pal)
	inset := func() float32 {
		w := a.PaneWidth()
		return max(pageInset, min(48, w*.043))
	}
	width := func() float32 { return a.PaneWidth() - 2*inset() }
	compact := ui.NewMemo(func() bool { return width() < max(590, fontPx(620)) })
	return func() {
		ui.Column().Key("dashboard").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(func() s.Edges {
			return s.Pad(0, inset(), min(66, ui.Current().Size().Get().Height*.04), inset())
		})).Children(func() {
			a.homeHero(pal, width, compact, hero)
			workspaceRule(pal)
			a.homeServices(pal, width, compact)
			workspaceRule(pal)
			a.homeDashboard(pal, width)
		})
	}
}
