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

import "testing"

func TestTransparentInbounds(t *testing.T) {
	tr := func(key string) string { return key }
	f := newInbounds()
	s := Settings{Tun: "auto", LAN: "auto"}
	if problem := f.read(&s, tr); problem != "" || s.ProxyEnabled != "0" || s.TCPMode != "tproxy" || s.UDPMode != "tproxy" || s.TunRoute != "auto" ||
		s.TProxyPort+s.RedirPort+s.HTTPPort+s.SocksPort+s.Port != "" {
		t.Fatalf("unexpected default overrides: %+v, %s", s, problem)
	}
	f.enabled.Set("1")
	f.tcp.Set("off")
	f.udp.Set("off")
	if f.read(&s, tr) == "" {
		t.Fatal("accepted empty protocols")
	}
	f.tcp.Set("tproxy")
	f.udp.Set("tproxy")
	s.Tun, s.LAN = "0", "0"
	if problem := f.read(&s, tr); problem != "" || s.TProxyPort != "" || s.Tun != "0" || s.LAN != "0" {
		t.Fatalf("transparent mode requires unrelated listeners: %+v, %s", s, problem)
	}
	f.tproxy.Set(" 7892 ")
	f.redir.Set("7892")
	if problem := f.read(&s, tr); problem != "" || s.RedirPort != "7892" {
		t.Fatal("inactive Redirect port should be retained without blocking TProxy", problem)
	}
	f.tcp.Set("redirect")
	if f.read(&s, tr) == "" {
		t.Fatal("accepted two active listeners on the same port")
	}
	f.tcp.Set("tproxy")
	f.http.Set("7892")
	if f.read(&s, tr) == "" {
		t.Fatal("accepted duplicate ports")
	}
	f.http.Set("65536")
	if f.read(&s, tr) == "" {
		t.Fatal("accepted invalid port")
	}
	f.http.Set("")
	f.clients.Set("0")
	f.local.Set("0")
	if f.read(&s, tr) == "" {
		t.Fatal("accepted empty scope")
	}
	f.clients.Set("1")
	s.Tun = "1"
	f.route.Set("1")
	if f.read(&s, tr) != "" || s.Tun != "0" || s.TunRoute != "1" {
		t.Fatal("interception must disable TUN without discarding its routing settings")
	}
	f.route.Set("0")
	if problem := f.read(&s, tr); problem != "" || s.TProxyPort != "7892" {
		t.Fatal(problem)
	}
}
