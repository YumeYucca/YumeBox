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
	"io"
	"sync"
	"syscall/js"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/webasset"
	"github.com/oschwald/maxminddb-golang"
)

// Share one decoded copy and a single in-flight fetch. Retry a failed
// download on the next route change instead of caching the error forever.
var asnCache struct {
	sync.Mutex
	data []byte
}

func asnBytes() ([]byte, error) {
	asnCache.Lock()
	defer asnCache.Unlock()
	if asnCache.data != nil {
		return asnCache.data, nil
	}
	compressed, err := loadASN()
	if err != nil {
		return nil, err
	}
	data, err := decodeASN(compressed)
	if err == nil {
		asnCache.data = data
	}
	return data, err
}

func decodeASN(compressed []byte) ([]byte, error) {
	if data := inflateASN(compressed); data != nil {
		return data, nil
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func inflateASN(compressed []byte) []byte {
	stream := js.Global().Get("DecompressionStream")
	if stream.Type() != js.TypeFunction {
		return nil
	}
	// Older engines may expose only part of the Streams API.
	defer func() { recover() }()
	body := webasset.Blob(compressed, "application/gzip").Call("stream").Call("pipeThrough", stream.New("gzip"))
	buffer := webasset.Await(js.Global().Get("Response").New(body).Call("arrayBuffer"))
	if !buffer.Truthy() {
		return nil
	}
	data := make([]byte, buffer.Get("byteLength").Int())
	js.CopyBytesToGo(data, js.Global().Get("Uint8Array").New(buffer))
	return data
}

func (Manager) openASN() (*maxminddb.Reader, error) {
	data, err := asnBytes()
	if err != nil {
		return nil, err
	}
	return maxminddb.FromBytes(data)
}
