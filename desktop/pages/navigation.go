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

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/egoist/mygo/ui"
)

func (a *session) setMode(mode string) {
	a.refresh(func(ctx context.Context) error { return a.client.SetMode(ctx, mode) })
}

func controllerActions(pal *dashboard.Palette, tr func(string) string, layout ui.Reader[dashboard.Layout], online ui.Reader[bool], busy func() bool, configure, connect, disconnect func()) {
	actions := dashboard.ActionWidth(tr("配置")) + max(dashboard.ActionWidth(tr("面板连接")), dashboard.ActionWidth(tr("断开")))
	minimum := actions + 2*dashboard.ToolbarGap + dashboard.MiniTabsWidth(len(dashboard.RoutingModes))
	compact := func() bool { return layout.Get().Tools < max(320, minimum) }
	ui.Show(online.Get, func() {
		dashboard.Action(pal, "configure", "settings", tr("配置"), pal.ToolIcon, compact, configure)
		dashboard.Action(pal, "disconnect", "square", tr("断开"), pal.Danger, compact, disconnect)
	}, func() {
		dashboard.Action(pal, "configure", "server-cog", tr("配置"), pal.ToolIcon, compact, configure)
		dashboard.Action(pal, "connect", "power", tr("面板连接"), pal.ToolActive, compact, connect).Disabled(busy)
	})
}
