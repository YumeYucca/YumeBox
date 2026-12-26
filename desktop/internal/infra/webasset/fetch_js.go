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

package webasset

import (
	"context"
	"errors"
	"syscall/js"
	"time"
)

// Fetch resolves only names in the build manifest. The browser verifies the
// content hash before any compressed bytes reach a decoder.
func Fetch(ctx context.Context, name string) (data []byte, err error) {
	unavailable := errors.New("unavailable dashboard asset")
	defer func() {
		if recover() != nil {
			data, err = nil, unavailable
		}
	}()
	win := js.Global()
	assets := win.Get("yumeboxAssets")
	if !assets.Truthy() || !assets.Get(name).Truthy() {
		return nil, unavailable
	}
	entry := assets.Get(name)
	controller := win.Get("AbortController").New()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { controller.Call("abort") })
	defer stop()
	response := Await(win.Call("fetch", entry.Get("file"), map[string]any{
		"integrity": entry.Get("integrity"), "signal": controller.Get("signal"),
		"credentials": "omit", "redirect": "error", "mode": "same-origin",
	}))
	if !response.Truthy() || !response.Get("ok").Bool() {
		return nil, unavailable
	}
	buffer := Await(response.Call("arrayBuffer"))
	if !buffer.Truthy() || buffer.Get("byteLength").Int() != entry.Get("size").Int() {
		return nil, unavailable
	}
	data = make([]byte, buffer.Get("byteLength").Int())
	js.CopyBytesToGo(data, win.Get("Uint8Array").New(buffer))
	return data, nil
}
