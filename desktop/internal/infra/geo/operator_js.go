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
	"compress/gzip"
	"embed"
	"io"
	"sync"

	"github.com/oschwald/maxminddb-golang"
)

//go:embed asn
var bundledASN embed.FS

// Only expand the database after a successful IP check. A development
// build without the packaged database can still show the address.
var asnBytes = sync.OnceValues(func() ([]byte, error) {
	file, err := bundledASN.Open("asn/GeoLite2-ASN.mmdb.gz")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
})

func (Manager) openASN() (*maxminddb.Reader, error) {
	data, err := asnBytes()
	if err != nil {
		return nil, err
	}
	return maxminddb.FromBytes(data)
}
