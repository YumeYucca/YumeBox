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

package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientBypassesEnvProxyAndSetsHeaderTimeout(t *testing.T) {
	c, err := New("http://127.0.0.1:9090", "secret-token")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	tr, ok := c.client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("expected *http.Transport, got %T", c.client.Transport)
	}
	if tr.Proxy != nil {
		t.Fatal("expected controller transport to disable environment proxy")
	}
	if tr.ResponseHeaderTimeout != 0 {
		t.Fatalf("expected controller transport ResponseHeaderTimeout = 0 (governed by ctx), got %v", tr.ResponseHeaderTimeout)
	}
	if streamTransport.Proxy != nil || streamTransport.ResponseHeaderTimeout <= 0 {
		t.Fatalf("expected streamTransport proxy=nil and ResponseHeaderTimeout>0, got proxySet=%v timeout=%v", streamTransport.Proxy != nil, streamTransport.ResponseHeaderTimeout)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	live, err := New(srv.URL, "secret-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := live.SetMode(context.Background(), "rule"); err != nil {
		t.Fatalf("SetMode failed: %v", err)
	}
}

func TestIsCleartextRemote(t *testing.T) {
	cases := []struct {
		addr string
		want bool
	}{
		{"http://127.0.0.1:9090", false},
		{"http://localhost:9090", false},
		{"http://foo.localhost:9090", false},
		{"http://[::1]:9090", false},
		{"https://192.168.1.10:9090", false},
		{"https://proxy.example.com:9090", false},
		{"http://192.168.1.10:9090", true},
		{"http://proxy.example.com:9090", true},
		{"not-a-url", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := IsCleartextRemote(tc.addr); got != tc.want {
			t.Errorf("IsCleartextRemote(%q) = %v, want %v", tc.addr, got, tc.want)
		}
	}
}
