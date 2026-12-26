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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	homeTab = iota
	proxyTab
	connectionTab
	ruleTab
	resourceTab
	logTab
)

var body = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0))

func contentWidth() float32 { return min(880, ui.Current().Size().Get().Width-32) }
func narrow() bool          { return contentWidth() < 560 }

func scrollPage(content func()) {
	ui.ScrollView().Style(body, s.Gap(14)).Children(content)
}

func (a *session) navigation() {
	labels := [...]string{homeTab: "首页", proxyTab: "代理", connectionTab: "连接", ruleTab: "规则", resourceTab: "资源", logTab: "日志"}
	tabs := ui.TabsBase(a.active)
	tabs.List.Label("控制器").Style(s.Width(s.Fill), s.NoShrink(true), s.Wrap(true), s.Gap(4)).Children(func() {
		for _, label := range labels {
			tabs.Tab().Label(label).Key("tab-"+label).Style(s.Width(func() float32 {
				if narrow() {
					return (contentWidth() - 9) / 3
				}
				return (contentWidth() - 21) / 6
			}), s.Grow(1), s.Height(34), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.Surface), s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))).Children(func() { ui.Text(label) })
		}
	})
	ui.TabPanels(a.active, func() { scrollPage(a.dashboard) }, a.proxiesPage, a.connectionsPage, a.rulesPage, a.resourcesPage, a.logsPage).Style(body, s.Gap(10))
}

// The page owns its filters and scroll position even when details replace the list.
func splitDetails(selected func() bool, list, details func()) {
	pane := ui.Column().Style(body, s.Gap(8))
	size := pane.Size()
	pane.Children(func() {
		ui.Show(func() bool { return !narrow() || !selected() }, list)
		ui.Show(selected, func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(func() float32 {
				h := size.Get().Height
				if narrow() {
					return h
				}
				return h / 2
			}), s.NoShrink(true), s.Gap(8), s.Padding(8), s.Background(s.Palette.Surface), s.Radius(12)).Children(details)
		})
	})
}
