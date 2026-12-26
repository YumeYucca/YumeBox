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

package geo

import (
	"bytes"
	"compress/gzip"
	"syscall/js"
	"testing"
)

func TestBrowserASNDoesNotBlockEventLoop(t *testing.T) {
	if js.Global().Get("DecompressionStream").Type() != js.TypeFunction {
		t.Skip("native decompression unavailable")
	}
	want := bytes.Repeat([]byte("test ASN data"), 4096)
	var compressed bytes.Buffer
	w := gzip.NewWriter(&compressed)
	if _, err := w.Write(want); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	// A queued microtask cannot run during synchronous WASM inflation.
	tick := make(chan struct{})
	callback := js.FuncOf(func(js.Value, []js.Value) any {
		close(tick)
		return nil
	})
	js.Global().Call("queueMicrotask", callback)
	got, err := decodeASN(compressed.Bytes())
	select {
	case <-tick:
	default:
		t.Error("ASN lookup blocked the browser event loop")
		<-tick
	}
	callback.Release()
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("bad decoded ASN data, got %d bytes, err=%v", len(got), err)
	}
}
