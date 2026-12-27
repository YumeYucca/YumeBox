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

	"github.com/YumeYucca/YumeBox/desktop/internal/locale"
	"github.com/egoist/mygo/ui"
)

func init() {
	panelPref = func(platform, key string) (value string) {
		withStorage(func(storage js.Value) {
			if field := storage.Call("getItem", "yumebox."+platform+"."+key); field.Type() == js.TypeString {
				value = field.String()
			}
		})
		return value
	}
	savePanelPref = func(platform, key, value string) (saved bool) {
		withStorage(func(storage js.Value) {
			storage.Call("setItem", "yumebox."+platform+"."+key, value)
			saved = true
		})
		return saved
	}
	browserLanguage = func(platform string) panelLanguage {
		system := locale.FromTag(js.Global().Get("navigator").Get("language").String())
		if platform == "OpenWrt" {
			// LuCI sets the language on its own document, outside our iframe.
			if tag := js.Global().Get("parent").Get("document").Get("documentElement").Get("lang").String(); tag != "" {
				system = locale.FromTag(tag)
			}
		}
		key := "yumebox." + platform + ".language"
		var saved string
		withStorage(func(storage js.Value) { saved = storage.Call("getItem", key).String() })
		l := newPanelLanguage(system, saved)
		ui.Watch(l.choice.Get, func(choice, previous string) {
			js.Global().Get("document").Get("documentElement").Set("lang", locale.Tag(l.code()))
			if previous != "" {
				withStorage(func(storage js.Value) { storage.Call("setItem", key, choice) })
			}
		})
		return l
	}
}

// Browsers can deny storage in private or sandboxed frames.
func withStorage(use func(js.Value)) {
	defer func() { recover() }()
	use(js.Global().Get("Reflect").Call("get", js.Global(), "localStorage"))
}
