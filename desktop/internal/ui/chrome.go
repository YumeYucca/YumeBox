// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"time"

	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	sheet      = s.LightDark(s.Hex("#ffffff"), s.Hex("#20252f"))
	ink        = s.LightDark(s.Hex("#202831"), s.Hex("#f2f5fa"))
	wash       = s.LightDark(s.Hex("#edf1f4"), s.Hex("#303844"))
	edge       = s.LightDark(s.Hex("#ffffffbb"), s.Hex("#ffffff10"))
	white      = s.Hex("#ffffff")
	overlay    = s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
	softShadow = s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(15, 42, 65, .06)})
	touch      = s.Of(s.Cursor(s.CursorPointer), s.Pressed(s.Scale(.98)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 125 * time.Millisecond, Ease: ui.EaseOut}, Pose: true, Colors: true}))
	pageIn     = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 165 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}), s.Enter(s.Opacity(.7), s.Y(3)))
)

func symbol(name string, size int) {
	ui.Icon(symbols[name]).Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

func (a *workspace) titleBar(width int) {
	bar := a.window.TitleBar()
	hero := func() bool { return a.page.Get() == "首页" && !a.cfg.Get().Classic }
	ui.Row().DragWindow().Style(row, s.NoShrink(true), s.Dynamic(func() s.Attr {
		b := bar.Get()
		fg := ink
		if hero() {
			fg = white
		}
		return s.Of(s.Height(max(54, b.Height)), s.Padding(0, b.Right+18, 0, b.Left+24), s.TextColor(fg))
	})).Children(func() {
		if width == 0 {
			ui.Image(icon).Style(s.Width(28), s.Height(28))
		}
		if width == 1 || width == 0 {
			ui.Text("YumeBox").Style(s.FontWeight(s.Bold), s.FontSize(15))
		}
		ui.Show(func() bool { return a.page.Get() == "首页" }, func() {
			ui.Show(hero, func() { a.stateBadge() })
		}, func() {
			if width == 2 {
				ui.Row().Style(row, s.Gap(8)).Children(func() {
					symbol("house", 14)
					ui.Button("YumeBox").Label(a.tr("首页")).Style(touch, s.Height(26), s.Padding(0, 4), s.FontSize(13), s.BorderWidth(0), s.Background(s.Transparent), s.TextColor(ink), s.Hover(s.Background(sheet))).OnClick(func() { a.navigate("首页") })
					symbol("right", 12)
					ui.Text(func() string {
						if a.page.Get() == "设置" {
							return a.tr(a.settingsTab.Get())
						}
						if a.remote.Get() {
							return a.tr("外部控制器")
						}
						if p, ok := a.library.Get().Current(); ok {
							return p.Name
						}
						return a.kernelLabel()
					}).Style(muted, s.MaxWidth(260), s.SingleLine(true))
				})
			}
		})
		a.feedback()
		ui.Show(func() bool { return a.page.Get() == "首页" }, func() {
			ui.Button("").Label(a.tr("主题与首页")).Tooltip(a.tr("主题与首页")).Style(touch, s.Width(34), s.Height(34), s.Padding(0), s.Radius(13), s.BorderWidth(1), s.BorderColor(white.Alpha(.28)), s.Background(sheet.Alpha(.9)), s.TextColor(ink), s.Hover(s.Background(sheet))).OnClick(a.openAppearance).Children(func() { symbol("sparkles", 18) })
		})
	})
}

func (a *workspace) openAppearance() { a.settingsTab.Set("主题与首页"); a.navigate("设置") }
func (a *workspace) pageHeader(page string) {
	ui.Row().Style(row, s.Gap(12)).Children(func() {
		for _, item := range sections {
			if item.label == page {
				ui.Box().Style(s.Width(40), s.Height(40), s.Radius(14), s.Background(sheet), s.TextColor(accent), s.Align(s.Center), s.Justify(s.Center), softShadow).Children(func() {
					name := item.icon
					if page == "流量统计" {
						name = "activity"
					}
					pageSymbol(name, 21)
				})
			}
		}
		ui.Text(func() string {
			if page == "配置" && a.form.Get() != nil {
				return a.tr("配置编辑器")
			}
			return a.tr(page)
		}).Style(heading, stretch, s.TextColor(ink))
		a.stateBadge()
	})
}

func (a *workspace) stateBadge() {
	ui.Row().Style(row, s.Gap(7), s.Padding(7, 13), s.Radius(18), s.Background(sheet), softShadow).Children(func() {
		ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(func() s.Color {
			if a.remote.Get() || a.local.Get().Phase == engine.Running {
				return s.Hex("#20b886")
			}
			if a.local.Get().Phase == engine.Failed {
				return s.Hex("#e16d75")
			}
			return s.Hex("#96a3af")
		}))
		ui.Text(func() string { return a.tr(a.status()) }).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink))
	})
}

func (a *workspace) nav(label, name string, compact, bottom bool) ui.Element {
	align := s.Start
	if compact {
		align = s.Center
	}
	return ui.Button("").Label(a.tr(label)).Tooltip(a.tr(label)).Style(s.Height(46), s.Radius(14), s.BorderWidth(0), s.Gap(14), s.Padding(0, 14), s.Justify(align), touch, s.Dynamic(func() s.Attr {
		selected := a.page.Get() == label
		fg, bg := white.Alpha(.82), s.Transparent
		hover := white.Alpha(.12)
		if bottom {
			fg, hover = ink, wash
		}
		if selected {
			fg, bg = white, white.Alpha(.17)
			if bottom {
				fg, bg = accent, accent.Alpha(.1)
			}
			hover = bg
		}
		return s.Of(s.Background(bg), s.TextColor(fg), s.Hover(s.Background(hover)))
	})).OnClick(func() {
		if a.page.Peek() != label {
			a.navigate(label)
		}
	}).Children(func() {
		ui.Show(func() bool { return a.page.Get() == label }, func() {
			indicator := ui.Box().Style(s.Position(s.Absolute), s.Radius(2), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 195 * time.Millisecond, Ease: ui.EaseOut}, Match: "active-page"}))
			if bottom {
				indicator.Style(s.Left(s.Percent(40)), s.Width(20), s.Height(3), s.Bottom(2), s.Background(accent))
			} else {
				indicator.Style(s.Top(13), s.Left(0), s.Width(4), s.Height(19), s.Background(s.Hex("#a9f2d4")))
			}
		})
		symbol(name, 20)
		if !compact {
			ui.Text(a.tr(label)).Style(s.FontSize(15), s.FontWeight(s.Medium), s.SingleLine(true))
		}
	})
}

func (a *workspace) sidebar(compact bool) {
	width := 198
	if compact {
		width = 76
	}
	ui.Column().Style(s.Width(width), s.NoShrink(true), s.Padding(0, 12, 16, 12), s.Gap(5), s.TextColor(white)).Children(func() {
		ui.Row().DragWindow().Style(s.Height(20), s.NoShrink(true))
		ui.Row().Style(row, s.Padding(0, 7), s.Height(44), touch).OnClick(func() { a.collapsed.Set(!a.collapsed.Peek()) }).Children(func() {
			ui.Image(icon).Style(s.Width(37), s.Height(37))
			if !compact {
				ui.Text("YumeBox").Style(s.FontWeight(s.Bold), s.FontSize(18), s.SingleLine(true), stretch)
				symbol("rail", 15)
			}
		})
		ui.Show(func() bool { return a.window.Size().Get().Height >= 660 }, func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(4), s.Padding(22, 0, 27, 0)).Children(func() {
				if compact {
					for _, part := range []string{"15", "04"} {
						ui.Text(func() string { return a.clock.Get().Format(part) }).Style(s.FontWeight(s.Semibold), s.FontSize(25))
					}
				} else {
					ui.Text(func() string { return a.clock.Get().Format("15:04") }).Style(s.FontWeight(s.Semibold), s.FontSize(39), s.LetterSpacing(-1))
					ui.Text(func() string { return a.dateLabel(a.clock.Get()) }).Style(s.FontSize(12), s.TextColor(white.Alpha(.8)))
				}
			})
		}, func() { ui.Box().Style(s.Height(16)) })
		for i, item := range sections {
			if i == 3 {
				ui.Box().Style(s.Height(1), s.Margin(11, 10), s.Background(white.Alpha(.18)))
			}
			if i == 6 {
				ui.Spacer()
			}
			a.nav(item.label, item.icon, compact, false)
		}
	})
}
