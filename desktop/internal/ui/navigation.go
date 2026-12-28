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
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"runtime"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/lucide"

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
}

var settingsPages = []settingsPage{
	{"system-proxy", "系统代理", "system proxy port 系统代理 端口", lucide.Globe()},
	{"tun", "虚拟网卡", "tun 虚拟网卡", lucide.Shield()},
	{"kernel", "内核", "mihomo kernel 内核", lucide.Cpu()},
	{"controller", "控制器", "controller remote Mihomo 控制器 远程 外部", lucide.ServerCog()},
	{"startup", "启动", "startup launch tray 启动 开机 托盘", lucide.Clock()},
	{"appearance", "外观", "appearance theme language font 外观 主题 语言 字体 字号 字重", lucide.Paintbrush()},
	{"about", "关于", "about version license update nightly 关于 版本 许可 更新 日志", lucide.Info()},
}

type tabLayout = dashboard.TabLayout

const (
	tabFull  = dashboard.TabFull
	tabEqual = dashboard.TabEqual
	tabTight = dashboard.TabTight
	tabMini  = dashboard.TabMini
)

func tabContent(pal *palette, button ui.Element, label, icon string, layout tabLayout) ui.Element {
	return dashboard.TabContent(dashboard.Colors(pal.dark), button, label, icon, layout)
}
func (a *workspace) tabs() *dashboard.Tabs { a.sliders.Tr = a.tr; return &a.sliders }
func (a *workspace) slidingThumb(key string, pal *palette, bar ui.Element, buttons []ui.Element, selected func() int, radius float32) {
	a.tabs().SlidingThumb(key, dashboard.Colors(pal.dark), bar, buttons, selected, radius)
}
func (a *workspace) tabBar(pal *palette, key string, items []navigationItem, active *Signal[int], layout tabLayout) ui.Element {
	return a.tabs().Bar(dashboard.Colors(pal.dark), key, tabItems(items), active, layout)
}
func tabItems(items []navigationItem) []dashboard.Item {
	entries := make([]dashboard.Item, len(items))
	for i, item := range items {
		entries[i] = dashboard.Item{Title: item.title, Icon: item.icon}
	}
	return entries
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
			if runtime.GOOS == "js" {
				// Composite inside the fixed rounded pane. Moving nested clips
				// otherwise rebuilds a viewport-sized mask on the CPU per frame.
				page.Cache()
			}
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
		s.Hover(s.Background(pal.rowHover)), s.Pressed(s.Background(pal.rowPressed)),
	)
}
