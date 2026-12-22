// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	homeSectionPadding = 18
	homeSectionGap     = 14
	homeDotPitch       = 9
	homeDotDiameter    = 5
)

func homeStatsRow() ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.MinHeight(28), s.Align(s.Center), s.Wrap(true), s.Gap(20))
}

func homeMetricStyle(pal *palette) s.Attr {
	return s.Of(s.FontSize(fontPx(15)), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true), s.TextColor(pal.text))
}

func homeSummaryStyle(pal *palette) s.Attr {
	return s.Of(s.FontSize(fontPx(14)), s.FontWeight(550), s.FontFeatures("tnum"), s.SingleLine(true), s.TextColor(pal.textMuted))
}

func (a *workspace) overview(pal *palette) {
	inset := func() float32 {
		w := a.paneWidth()
		return max(pageInset, min(48, w*.043), (w-1340)/2)
	}
	width := func() float32 { return a.paneWidth() - 2*inset() }
	compact := ui.NewMemo(func() bool { return width() < max(590, fontPx(620)) })
	ui.ScrollView().Key("home").Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0)).Children(func() {
		ui.Column().Key("dashboard").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(func() s.Edges {
			return s.Pad(0, inset(), min(66, ui.Current().Size().Get().Height*.04), inset())
		})).Children(func() {
			a.homeHero(pal, width, compact)
			workspaceRule(pal)
			a.homeServices(pal, width, compact)
			workspaceRule(pal)
			a.homeDashboard(pal, width)
		})
	})
}
