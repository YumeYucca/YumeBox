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

// Package webasset lets the browser decode bundled assets outside Go's WASM runtime.
package webasset

import "syscall/js"

func Blob(data []byte, mime string) js.Value {
	bytes := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(bytes, data)
	return js.Global().Get("Blob").New([]any{bytes}, map[string]any{"type": mime})
}

// Await is for loader goroutines only. Return undefined on rejection so the
// caller can use its regular Go decoder.
func Await(promise js.Value) js.Value {
	result := make(chan js.Value, 1)
	resolve := js.FuncOf(func(_ js.Value, args []js.Value) any {
		result <- args[0]
		return nil
	})
	defer resolve.Release()
	reject := js.FuncOf(func(js.Value, []js.Value) any {
		result <- js.Undefined()
		return nil
	})
	defer reject.Release()
	promise.Call("then", resolve, reject)
	return <-result
}
