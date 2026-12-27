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
	"context"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	desktop "github.com/YumeYucca/YumeBox/desktop/internal/ui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *session) setMode(mode string) {
	a.refresh(func(ctx context.Context) error { return a.client.SetMode(ctx, mode) })
}

func controllerCards(pal *dashboard.Palette, tr func(string) string, inset func() float32, address, secret *ui.Signal[string], online ui.Reader[bool], busy func() bool, connect, disconnect, editSecret func()) {
	checked := func() bool { return online.Get() || busy() }
	action := func() string {
		if online.Get() {
			return tr("断开")
		}
		if busy() {
			return tr("取消连接")
		}
		return tr("连接控制器")
	}
	dashboard.SettingsGroupWithInset(pal, "", "", inset, func() {
		dashboard.SettingRow(pal, false, tr("控制其他 Mihomo 实例"), tr("通过外部控制器获取和切换节点，查看连接与流量。不会开放本机控制接口。"), func() {
			desktop.SettingSwitch("external-controller", tr("连接控制器"), checked, func(on bool) {
				if on {
					connect()
				} else {
					disconnect()
				}
			}).Label(action).Tooltip(action).Disabled(func() bool {
				return !checked() && strings.TrimSpace(address.Get()) == ""
			})
		})
		ui.Show(func() bool { return busy() && !online.Get() }, func() {
			ui.Text(tr("正在连接外部控制器")).Style(muted, s.PaddingBottom(10))
		})
	})

	compact := func() bool { return dashboard.PaneWidth() < dashboard.CompactPaneWidth }
	field := s.Of(s.Width(300), s.Height(34), s.When(compact, s.Width(s.Fill), s.Height(38)))
	input := func(key string, render func(string)) {
		label := tr(key)
		ui.Row().Style(s.Padding(11, 0), s.Gap(10), s.Align(s.Center),
			s.When(compact, s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(7))).Children(func() {
			ui.Text(label).Style(s.FontSize(13.5), s.TextColor(pal.Text), s.MinWidth(0), s.Grow(1), s.When(compact, s.Grow(0)))
			render(label)
		})
	}
	note := tr("连接成功后，此浏览器会记住控制器并自动重连。手动断开会清除密钥。")
	dashboard.SettingsGroupWithInset(pal, "", note, inset, func() {
		input("控制器地址", func(label string) {
			ui.TextInput(address).OnChange(disconnect).Label(label).Disabled(checked).Style(field)
		})
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(pal.Divider))
		input("访问密钥", func(label string) {
			ui.TextInput(secret).Password(true).Placeholder(func() string {
				if online.Get() {
					return ""
				}
				return tr("未设置密钥时留空")
			}).OnChange(editSecret).OnSubmit(connect).Label(label).Disabled(checked).Style(field)
		})
		ui.Show(func() bool { return controller.IsCleartextRemote(address.Get()) }, func() {
			ui.Text(tr("HTTP 会明文传输密钥，请仅在可信网络使用。")).Style(s.TextColor(s.Palette.Warning), s.PaddingBottom(10))
		})
	})
}

func controllerActions(pal *dashboard.Palette, tr func(string) string, layout ui.Reader[dashboard.Layout], online ui.Reader[bool], busy func() bool, configure, disconnect func()) {
	width := max(dashboard.ActionWidth(tr("面板连接")), dashboard.ActionWidth(tr("断开")))
	compact := func() bool {
		return layout.Get().Tools < width+dashboard.ToolbarGap+dashboard.MiniTabsWidth(len(dashboard.RoutingModes))
	}
	ui.Show(online.Get, func() {
		dashboard.Action(pal, "disconnect", "square", tr("断开"), pal.Danger, compact, disconnect)
	}, func() {
		dashboard.Action(pal, "connect", "power", tr("面板连接"), pal.ToolActive, compact, configure).Disabled(busy)
	})
}
