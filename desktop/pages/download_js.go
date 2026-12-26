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
	"time"
)

func init() {
	downloadLog = func(text string) {
		win := js.Global()
		blob := win.Get("Blob").New([]any{text}, map[string]any{"type": "text/plain;charset=utf-8"})
		url := win.Get("URL").Call("createObjectURL", blob)
		link := win.Get("document").Call("createElement", "a")
		link.Set("href", url)
		link.Set("download", "YumeBox.log")
		link.Call("click")
		time.AfterFunc(time.Second, func() { win.Get("URL").Call("revokeObjectURL", url) })
	}
}
