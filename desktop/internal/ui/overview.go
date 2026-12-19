// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"time"

	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	violet  = s.LightDark(s.Hex("#7058b8"), s.Hex("#c7bbff"))
	ocean   = s.LightDark(s.Hex("#236eaa"), s.Hex("#92cbff"))
	mint    = s.LightDark(s.Hex("#087858"), s.Hex("#70ddbe"))
	divider = s.LightDark(s.Hex("#20385116"), s.Hex("#ffffff20"))
)

func (a *workspace) expireNotices() {
	ui.Watch(a.notice.Get, func(message, previous string) {
		if message == "" {
			return
		}
		cancel := a.window.After(4*time.Second, func() {
			if a.notice.Peek() == message {
				a.notice.Set("")
			}
		})
		ui.OnCleanup(cancel)
	})
}

func (a *workspace) feedback() {
	ui.Spacer()
	ui.Show(func() bool { return a.problem.Get() != "" || a.task.Get() != "" || a.notice.Get() != "" }, func() {
		message := func() string {
			if problem := a.problem.Get(); problem != "" {
				return a.tr(problem)
			}
			if task := a.task.Get(); task != "" {
				return a.tr(task) + "…"
			}
			return a.tr(a.notice.Get())
		}
		ui.Row().Style(row, s.Padding(3, 5, 3, 12), s.MaxWidth(s.Percent(65)), s.Radius(16), s.Background(sheet), s.TextColor(ink), pageIn).Children(func() {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(func() s.Color {
				if a.problem.Get() != "" {
					return s.Hex("#d45672")
				}
				if a.busy.Get() {
					return ocean
				}
				return mint
			}))
			ui.Text(message).Style(muted, s.SingleLine(true), s.MinWidth(0)).Tooltip(message)
			ui.Button("").Label(func() string { return a.tr(funcLabel(a.busy.Get())) }).Style(touch, s.Width(26), s.Height(26), s.Radius(13), s.Background(wash), s.BorderWidth(0), s.Padding(0)).OnClick(func() {
				if a.busy.Peek() {
					if a.cancel != nil {
						a.cancel()
					}
					return
				}
				a.problem.Set("")
				a.notice.Set("")
			}).Children(func() { symbol("x", 14) })
		})
	})
}

func (a *workspace) scenery() {
	ui.DynamicOn(a.cfg.Get, func(cfg storage.Settings) {
		a.art(cfg, func() *ui.Bitmap { return a.picture.Get().full })
		shade := s.Hex("#121c37")
		ui.Box().Style(overlay, ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{At: 0, Color: shade.Alpha(.17)}, {At: .23, Color: shade.Alpha(.01)}, {At: .43, Color: shade.Alpha(.06)}, {At: .77, Color: shade.Alpha(.6)}, {At: 1, Color: shade.Alpha(.78)}}}))
		ui.Box().Style(overlay, ui.GradientFill(ui.LinearGradient{Angle: 65, Stops: []ui.GradientStop{{At: 0, Color: shade.Alpha(.75)}, {At: .58, Color: shade.Alpha(.12)}, {At: 1, Color: shade.Alpha(0)}}}))
	})
}

func (a *workspace) overview(cfg storage.Settings) {
	ui.DynamicOn(func() bool { return a.window.Size().Get().Width < 840 }, func(narrow bool) {
		gap, pad := 14, 26
		if narrow {
			gap, pad = 10, 16
		}
		ui.Column().Style(stretch, s.MinHeight(0), s.Padding(0, float32(pad), float32(pad), float32(pad)), s.Gap(gap), pageIn).Children(func() {
			ui.Spacer()
			ui.Row().Style(row, s.Align(s.End), s.Padding(0, 6, 10, 6), s.TextColor(white)).Children(func() {
				ui.Column().Style(stretch, s.Gap(6)).Children(func() {
					ui.Text(func() string { return greeting(a.clock.Get()) }).Style(s.FontSize(func() float32 {
						if a.window.Size().Get().Height < 625 {
							return 32
						}
						return 44
					}), s.LetterSpacing(-1.4), s.FontWeight(s.Bold))
					if cfg.Quote != "" {
						ui.Text(cfg.Quote).Style(s.FontSize(17), s.FontWeight(s.Medium), s.MaxLines(2))
					}
					if cfg.Author != "" {
						ui.Text("—  "+cfg.Author).Style(s.TextColor(white.Alpha(.87)), s.FontSize(13), s.SingleLine(true))
					}
				})
				ui.Show(func() bool { return a.local.Get().Phase == engine.Running && !a.local.Get().Preview }, func() {
					ui.Row().Style(row, s.Gap(7), s.Padding(8, 13), s.Radius(15), s.Background(s.Hex("#12203966"))).Children(func() {
						symbol("clock", 16)
						ui.Text(func() string {
							elapsed := max(0, int(a.clock.Get().Sub(a.local.Get().Started).Seconds()))
							return fmt.Sprintf("%02d:%02d:%02d", elapsed/3600, elapsed/60%60, elapsed%60)
						}).Style(s.FontWeight(s.Semibold))
					})
				})
			})
			ui.Row().Style(s.Height(132), s.Align(s.Stretch), s.Gap(gap), s.NoShrink(true)).Children(func() {
				a.speedPane(cfg, narrow)
				a.shortcutPane(cfg, true)
				a.shortcutPane(cfg, false)
			})
			a.launchBar(cfg, narrow)
		})
	})
}

func frosted(el ui.Element, cfg storage.Settings) ui.Element {
	bg := s.Transparent
	if cfg.Flat {
		bg = sheet
	}
	return el.Style(s.Radius(21), s.Background(bg), s.TextColor(ink), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(edge), softShadow)
}

func glassSurface(cfg storage.Settings) {
	if cfg.Flat {
		return
	}
	surface := ui.Box().Style(overlay)
	if !cfg.NoLens {
		surface.Material(glass.Glass{Style: glass.Clear, Clarity: float32(cfg.Clarity)})
	} else if cfg.Blur > 0 {
		surface.Material(glass.Blur{Radius: float32(min(cfg.Blur, 18))})
	}
	ui.Box().Style(overlay, s.Background(sheet.Alpha(.85)))
}

func pageSymbol(iconName string, size int) {
	ui.Icon(symbols[iconName]).Style(s.Width(size), s.Height(size), s.NoShrink(true), ui.Animate(&ui.Transition{Match: "page-icon-" + iconName, Fly: true, Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 295 * time.Millisecond, Bounce: .06}}}))
}

func paneHeader(iconName, label string, color s.Color) {
	ui.Row().Style(row, s.Gap(8), s.TextColor(color)).Children(func() {
		pageSymbol(iconName, 17)
		ui.Text(label).Style(s.FontWeight(s.Semibold), s.FontSize(13), stretch, s.SingleLine(true))
		symbol("right", 14)
	})
}
