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
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
)

func TestBrowserSnapshotMatchesController(t *testing.T) {
	var c Client
	for _, raw := range []string{
		`{"connections":null,"memory":42}`,
		`{"connections":[]}`,
		`{"downloadTotal":9007199254740993,"other":[{}],"connections":[{"id":"x","metadata":{"host":"abc"},"chains":["a"],"upload":8}],"uploadTotal":13,"memory":91}`,
	} {
		var got, want traffic.Metrics
		if json.Unmarshal([]byte(raw), &want) != nil || c.decodeConnections(t.Context(), strings.NewReader(raw), -1, &got) != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("snapshot mismatch for %s: %+v", raw, got)
		}
	}
	for _, raw := range []string{`{"connections":[{}`, `{"connections":{}}`, `{}{}`, `{"connections":[{"id":2}]}`} {
		if c.decodeConnections(t.Context(), strings.NewReader(raw), -1, new(traffic.Metrics)) == nil {
			t.Fatal(raw)
		}
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if c.decodeConnections(ctx, strings.NewReader(`{}`), -1, new(traffic.Metrics)) != context.Canceled {
		t.Fatal("published canceled snapshot")
	}
}

func TestBrowserSnapshotStream(t *testing.T) {
	var c Client
	var got traffic.Metrics
	const raw = `{"connections":[{"id":"first","metadata":{"host":"東京"}}],"memory":77}`
	if err := c.decodeConnections(t.Context(), iotest.OneByteReader(strings.NewReader(raw)), -1, &got); err != nil {
		t.Fatal(err)
	}
	if got.Memory != 77 || len(got.Connections) != 1 || got.Connections[0].Host() != "東京" {
		t.Fatalf("fragmented snapshot: %+v", got)
	}
	for _, bad := range []io.Reader{
		strings.NewReader(`{"connections":[{"id":"second"},`),
		io.MultiReader(strings.NewReader(`{"memory":1}`), iotest.ErrReader(io.ErrUnexpectedEOF)),
	} {
		if c.decodeConnections(t.Context(), bad, -1, &got) == nil || got.Memory != 77 || got.Connections[0].ID != "first" {
			t.Fatal("published an incomplete response")
		}
	}
}

func TestBrowserSnapshotLimit(t *testing.T) {
	var c Client
	const raw = `{"memory":1}`
	body := raw + strings.Repeat(" ", maxResponseSize-len(raw)+1)
	var got traffic.Metrics
	if err := c.decodeConnections(t.Context(), strings.NewReader(body[:maxResponseSize]), -1, &got); err != nil {
		t.Fatal(err)
	}
	got.Memory = 42
	if c.decodeConnections(t.Context(), strings.NewReader(body), -1, &got) == nil || got.Memory != 42 {
		t.Fatal("accepted an oversized response with trailing whitespace")
	}
}

type snapshotBody string

func (data snapshotBody) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data))), ContentLength: -1}, nil
}

// Run under js/wasm to include the browser's incremental decoder. LuCI does
// not advertise a length, and each poll must preserve the previous snapshot.
func BenchmarkConnectionPoll(b *testing.B) {
	for _, n := range []int{100, 1500, 3000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var raw strings.Builder
			raw.WriteString(`{"uploadTotal":12345,"downloadTotal":200000,"connections":[`)
			for i := range n {
				if i != 0 {
					raw.WriteByte(',')
				}
				fmt.Fprintf(&raw, `{"id":"id-%d","metadata":{"host":"example.org","network":"tcp","type":"Tun","destinationIP":"192.0.2.15","destinationPort":"443","sourceIP":"192.0.2.12","sourcePort":"%d","process":"chrome","dnsMode":"fake-ip","destinationGeoIP":["US"],"destinationIPASN":"AS123","processPath":"Browser/chrome.exe","inboundName":"DEFAULT-TUN"},"upload":23456,"download":3456789,"start":"2026-12-01T00:00:00Z","chains":["JP 01","Proxy"],"rule":"DomainSuffix","rulePayload":"example.org"}`, i, i+5000)
			}
			raw.WriteString(`]}`)
			c, err := New("http://127.0.0.1", "")
			if err != nil {
				b.Fatal(err)
			}
			c.client.Transport = snapshotBody(raw.String())
			poll := func() *traffic.Metrics {
				m := new(traffic.Metrics)
				if err := c.Connections(b.Context(), m); err != nil || len(m.Connections) != n {
					b.Fatalf("poll returned %d rows: %v", len(m.Connections), err)
				}
				return m
			}
			previous := poll()
			previous.Sampled = time.Now()
			b.ReportAllocs()
			for b.Loop() {
				next := poll()
				next.Compare(previous, time.Now())
				previous = next
			}
		})
	}
}
