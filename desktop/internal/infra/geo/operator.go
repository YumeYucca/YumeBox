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
	"net"
	"strconv"
	"strings"

	"github.com/oschwald/maxminddb-golang"
)

// ExitOperator looks up the observed egress address locally, not the proxy server's address.
func (m Manager) ExitOperator(address string) string {
	ip := net.ParseIP(address)
	if ip == nil {
		return ""
	}
	path, _ := m.Source("GeoLite2-ASN.mmdb")
	db, err := maxminddb.Open(path)
	if err != nil {
		return ""
	}
	defer db.Close()
	var record struct {
		Number uint32 `maxminddb:"autonomous_system_number"`
		Name   string `maxminddb:"autonomous_system_organization"`
	}
	if err := db.Lookup(ip, &record); err != nil {
		return ""
	}
	name := strings.TrimSpace(record.Name)
	if record.Number == 0 {
		return name
	}
	asn := "AS" + strconv.FormatUint(uint64(record.Number), 10)
	if name == "" {
		return asn
	}
	return asn + " · " + name
}
