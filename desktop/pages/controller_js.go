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
	"syscall/js"

	"github.com/egoist/mygo/ui"
)

func init() {
	store := js.Global().Get("yumeboxController")
	if !store.Truthy() {
		return
	}
	browserControllerStore = controllerStore{
		load: func(restore func(string, string, bool)) {
			view := ui.Current()
			var done js.Func
			done = js.FuncOf(func(_ js.Value, args []js.Value) any {
				defer done.Release()
				if len(args) == 0 || !args[0].Truthy() {
					return nil
				}
				saved := args[0]
				address, reconnect := saved.Get("address").String(), saved.Get("reconnect").Truthy()
				var secret string
				if key := saved.Get("secret"); key.Type() == js.TypeString {
					secret = key.String()
				}
				view.Post(func() { restore(address, secret, reconnect) })
				return nil
			})
			store.Call("load").Call("then", done)
		},
		save: func(address, secret string, reconnect bool) {
			store.Call("save", address, secret, reconnect)
		},
	}
}
