// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/lucide"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type navigationItem struct{ title, icon string }

// settingsPage is a page of the Settings window.
type settingsPage struct {
	id       string
	title    string
	keywords string
	icon     *ui.SVG
	color    s.Color
}

var settingsPages = []settingsPage{
	{"network", "网络", "network port tun dns service proxy 网络 端口 模式 系统代理 服务", lucide.Globe(), hx(0x0878ef)},
	{"controller", "控制器", "controller remote backend 控制器 后端 远程 外部", lucide.ServerCog(), hx(0x5555d6)},
	{"startup", "启动", "startup launch tray 启动 开机 托盘", lucide.Clock(), hx(0x22ac59)},
	{"appearance", "外观", "appearance theme language font 外观 主题 语言 字体 字号 字重", lucide.Paintbrush(), hx(0xe7365d)},
	{"backup", "备份", "backup restore export import 备份 恢复 导出", lucide.Files(), hx(0xef8410)},
	{"about", "关于", "about version license 关于 版本 许可", lucide.Info(), hx(0x737782)},
}

type tabLayout int

const (
	tabFull tabLayout = iota
	tabEqual
	tabTight
	tabMini
)

// Positions are fractions of the track so resizing the window during a
// slide doesn't leave the thumb pointing at an old screen coordinate.
type tabSpan struct{ x, width float32 }
type tabMotion struct {
	selected    int
	from, shown tabSpan
	start       time.Time
}

func (a *workspace) slidingThumb(key string, thumb s.Color, bar ui.Element, buttons []ui.Element, selected func() int, radius float32) {
	if a.sliders == nil {
		a.sliders = make(map[string]*tabMotion)
	}
	m := a.sliders[key]
	if m == nil {
		m = &tabMotion{}
		a.sliders[key] = m
	}
	ui.Effect(func() { _ = selected(); bar.Repaint() })
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		i := selected()
		if i < 0 || i >= len(buttons) || r.W <= 0 {
			return
		}
		b := buttons[i].LayoutBounds()
		parent := bar.LayoutBounds()
		target := tabSpan{(b.X - parent.X) / r.W, b.W / r.W}
		if m.selected != i {
			m.selected, m.from, m.start = i, m.shown, p.Now()
		}
		m.shown = target
		t := float32(p.Now().Sub(m.start)) / float32(220*time.Millisecond)
		if m.from.width > 0 && t >= 0 && t < 1 && !p.ReduceMotion() {
			t = ui.EaseOut(t)
			m.shown.x = m.from.x + (target.x-m.from.x)*t
			m.shown.width = m.from.width + (target.width-m.from.width)*t
			p.AnimationFrame()
		}
		box := ui.Rect{X: r.X + m.shown.x*r.W, Y: r.Y + b.Y - parent.Y, W: m.shown.width * r.W, H: b.H}
		p.Fill(box, thumb, radius)
	})
}

func (a *workspace) tabBar(pal *palette, key string, items []navigationItem, active *Signal[int], layout tabLayout) ui.Element {
	padding := float32(12)
	if layout == tabTight {
		padding = 6
	}
	if layout == tabMini {
		padding = 4
	}
	tabs := ui.TabsBase(active)
	bar := tabs.List.Key("tabs").Label(a.tr(key)).Style(s.NoShrink(true), s.Height(toolbarH), s.Padding(2), s.Radius(toolbarH/2), s.Background(pal.text.Alpha(.065)), s.Align(s.Center))
	if layout == tabEqual {
		bar.Style(s.Width(s.Fill))
	}
	buttons := make([]ui.Element, len(items))
	bar.Children(func() {
		for index, item := range items {
			label := a.tr(item.title)
			btn := tabs.Tab().Key("tab-"+item.title).Label(label).Style(
				s.Height(28), s.Radius(14), s.Padding(0, padding), s.Gap(7), s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(pal.textMuted), s.Hover(s.TextColor(pal.text)), s.Checked(s.TextColor(pal.card)),
			)
			buttons[index] = btn
			if layout == tabMini {
				btn.Tooltip(label).Style(s.MinWidth(miniTabW))
			}
			if layout == tabEqual {
				btn.Tooltip(label).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(0, 6))
			}
			btn.Children(func() {
				if layout == tabMini {
					symbol(item.icon, 15)
					return
				}
				if layout == tabEqual && item.icon != "" {
					symbol(item.icon, 14)
				}
				ui.Text(label).Style(s.FontSize(fontPx(12.5)), s.FontWeight(500), s.MinWidth(0), s.Ellipsis("…"), s.SingleLine(true))
			})
		}
	})
	a.slidingThumb(key, pal.text.Alpha(.94), bar, buttons, active.Get, 14)
	return bar
}

func containsFold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}

// Retain scroll offsets across navigation without retaining the page or its effects.
type pageScrolls map[string]*ui.ScrollState

func (pages *pageScrolls) forPage(id string) *ui.ScrollState {
	if *pages == nil {
		*pages = make(pageScrolls)
	}
	if (*pages)[id] == nil {
		(*pages)[id] = ui.NewScrollState()
	}
	return (*pages)[id]
}

var (
	pageMotion = ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, 0, 1)}
	navMotion  = ui.Animation{Duration: 135 * time.Millisecond, Ease: ui.EaseOut}
)

func pageBody[T comparable](maxWidth float32, location func() T, backward func(next, prev T) bool, content func(T)) {
	var prev T
	var shift float32
	initial := true
	slide := ui.Animate(&ui.Transition{
		Pose: true, Opacity: true,
		Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 350 * time.Millisecond, Bounce: .1}},
	})
	// The outgoing page leaves in the direction of this navigation, even
	// when the user reverses direction before its entrance has settled.
	ui.Column().Style(
		s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Width(s.Fill), s.MaxWidth(maxWidth), s.AlignSelf(s.Center), s.Overflow(s.Clip),
	).ChildExit(s.Dynamic(func() s.Attr {
		return s.Of(s.TranslatePercent(-shift, 0), s.Opacity(0))
	})).Children(func() {
		ui.DynamicOn(location, func(next T) {
			page := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Width(s.Fill), s.Gap(12), s.Exit(s.Opacity(0)), slide)
			if !initial {
				shift = 30
				if backward(next, prev) {
					shift = -shift
				}
				page.Style(s.Enter(s.TranslatePercent(shift, 0), s.Opacity(0)))
			}
			prev, initial = next, false
			// Data changes may rebuild content without restarting the slide.
			page.Children(func() { ui.Dynamic(func() { content(next) }) })
		})
	})
}

func navSelection(pal *palette, selected func() bool) {
	ui.Box().PassThrough(true).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Radius(8), pal.selectionFill(), s.Opacity(func() float32 {
			if selected() {
				return 1
			}
			return 0
		}),
		ui.Animate(&ui.Transition{Opacity: true, Animation: navMotion}),
	)
}

func navRow(pal *palette) s.Attr {
	return s.Of(
		s.Height(max(rowH, fontPx(26))), s.NoShrink(true), s.Padding(0, 10, 0, 9), s.Gap(7),
		s.Align(s.Center), s.Justify(s.Start), s.Radius(8), s.Background(s.Transparent),
		s.Hover(s.Background(pal.rowHover)), s.Pressed(s.Background(pal.text.Alpha(.1))),
	)
}

func navigationIcon(icon *ui.SVG, color s.Color) {
	white := hx(0xffffff)
	ui.Box().Style(
		s.Width(22), s.Height(22), s.Radius(6), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		ui.GradientFill(ui.LinearGradient{Angle: 180, From: color.Mix(white, .22), To: color}),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(white))
	})
}
