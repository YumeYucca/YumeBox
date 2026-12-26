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
	"strconv"
	"syscall/js"

	"github.com/egoist/mygo/ui"
)

func init() {
	bindExitPrivacy = func(platform string, hidden *ui.Signal[bool]) {
		// Storage access can throw in sandboxed frames or private browsing.
		// Keep the session's default mask if preferences are unavailable.
		defer func() { recover() }()
		storage := js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
		key := "yumebox." + platform + ".hideExit"
		hidden.Set(storage.Call("getItem", key).String() != "false")
		ui.Watch(hidden.Get, func(hide, _ bool) {
			defer func() { recover() }()
			storage.Call("setItem", key, strconv.FormatBool(hide))
		})
	}
}
