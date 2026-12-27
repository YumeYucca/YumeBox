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
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) home(pal *palette) func() {
	h := dashboard.Home{
		Tr: a.tr, PaneWidth: a.paneWidth, Route: a.currentRoute, Clock: a.clock.Get,
		Online: func() bool { return a.remote.Get() || a.local.Get().Phase == engine.Running },
		Source: a.heroSource, Problem: func() string {
			if a.remote.Get() {
				return a.controllerError.Get()
			}
			return ""
		},
		Configure: func() {
			if a.remote.Peek() {
				a.openSettings("controller")
			} else {
				a.navigate("配置")
			}
		},
		Data: a.data, Metrics: a.metrics, LastChecks: a.lastChecks, HomeDelay: a.homeDelay, HideExit: a.hideExit, CheckRev: a.checkRev, NodeRev: a.nodeRev,
	}
	return h.Mount(dashboard.Colors(pal.dark))
}

func (a *workspace) heroSource() dashboard.Source {
	if a.remote.Get() {
		endpoint := a.connected.Get()
		if endpoint == "" {
			endpoint = a.tr("外部控制器")
		}
		return dashboard.Source{Icon: "server", Label: endpoint, Configured: true}
	}
	if p, ok := a.library.Get().Current(); ok {
		return dashboard.Source{Icon: "folder", Label: p.Name, Configured: true}
	}
	return dashboard.Source{Icon: "folder", Label: a.tr("拖入 YAML 文件，或添加订阅链接。"), Configured: false}
}

func trafficReading(pal *palette, down bool, hint func() string, content func()) ui.Element {
	row := ui.Row().Style(s.Gap(4), s.Align(s.Center)).Tooltip(hint)
	row.Children(func() {
		trafficArrow(pal, down)
		content()
	})
	return row
}

func trafficArrow(pal *palette, down bool) {
	icon, tone := "up", pal.textMuted
	if down {
		icon, tone = "down", pal.success
	}
	symbol(icon, 18).Style(s.TextColor(tone), s.NoShrink(true))
}
