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

func controllerActions(pal *dashboard.Palette, layout ui.Reader[dashboard.Layout], online ui.Reader[bool], busy func() bool, configure, connect, disconnect func()) {
	compact := func() bool { return layout.Get().Tools < 320 }
	ui.Show(online.Get, func() {
		dashboard.Action(pal, "configure", "settings", "配置", pal.ToolIcon, compact, configure)
		dashboard.Action(pal, "disconnect", "square", "断开", pal.Danger, compact, disconnect)
	}, func() {
		dashboard.Action(pal, "configure", "server-cog", "配置", pal.ToolIcon, compact, configure)
		dashboard.Action(pal, "connect", "power", "连接", pal.ToolActive, compact, connect).Disabled(busy)
	})
}
