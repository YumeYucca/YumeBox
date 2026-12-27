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
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/egoist/mygo/ui"
)

var bindExitPrivacy func(string, *ui.Signal[bool])

// The checks belong to the connected workspace, even while another tab is open.
func watchChecks(h *dashboard.Home, current ui.Reader[*session]) {
	ui.Watch(current.Get, func(a, _ *session) {
		if a == nil {
			h.HomeDelay.Set(nil)
			h.LastChecks.Set(dashboard.History{})
			return
		}
		a.monitor.WatchHome(h)
	})
}
