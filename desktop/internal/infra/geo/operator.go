// SPDX-License-Identifier: AGPL-3.0-only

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
