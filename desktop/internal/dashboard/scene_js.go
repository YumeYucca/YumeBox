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

package dashboard

import (
	"image"
	"syscall/js"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/webasset"
	"github.com/egoist/mygo/ui"
)

func init() {
	decodeScene = func(data []byte) *ui.Bitmap {
		if img := browserScene(data); img != nil {
			return ui.NewBitmap(img)
		}
		return mustDecodeBitmap(data)
	}
}

// Let the browser decode the original WebP asynchronously. Only copy pixels
// on a scene cache miss, preserving the full resolution and alpha channel.
func browserScene(data []byte) *image.NRGBA {
	win := js.Global()
	if win.Get("createImageBitmap").Type() != js.TypeFunction || win.Get("OffscreenCanvas").Type() != js.TypeFunction {
		return nil
	}
	// Canvas readback can be unavailable under browser privacy settings.
	defer func() { recover() }()
	bitmap := webasset.Await(win.Call("createImageBitmap", webasset.Blob(data, "image/webp")))
	if !bitmap.Truthy() {
		return nil
	}
	defer bitmap.Call("close")
	w, h := bitmap.Get("width").Int(), bitmap.Get("height").Int()
	canvas := win.Get("OffscreenCanvas").New(w, h)
	ctx := canvas.Call("getContext", "2d", map[string]any{"willReadFrequently": true})
	ctx.Call("drawImage", bitmap, 0, 0)
	pixels := ctx.Call("getImageData", 0, 0, w, h).Get("data")
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	js.CopyBytesToGo(img.Pix, pixels)
	return img
}
