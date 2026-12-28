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

func TestConnectionSnapshotMatchesController(t *testing.T) {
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

func TestConnectionSnapshotStream(t *testing.T) {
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

func TestConnectionSnapshotLimit(t *testing.T) {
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

func TestConnectionPollKeepsPreviousResultOnFailure(t *testing.T) {
	c, _ := New("http://127.0.0.1", "")
	var current traffic.Metrics
	c.client.Transport = snapshotBody(`{"connections":[{"id":"keep","upload":9}],"memory":42}`)
	if err := c.Connections(t.Context(), &current); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		`{"connections":[{"id":"keep","upload":10},{"id":"keep"}]}`,
		`{"connections":[{"id":"keep","upload":9},{"id":"keep"}]}`,
		`{"connections":[{"id":""}]}`,
		`{"connections":[{"id":"keep","upload":10}],"memory":false}`,
		`{"connections":[{"id":"keep","upload":10}]}{}`,
		`{"connections":[{"id":"keep","upload":9223372036854775808}]}`,
	} {
		c.client.Transport = snapshotBody(body)
		if err := c.Connections(t.Context(), &current); err == nil {
			t.Fatalf("accepted %s", body)
		}
		if current.Memory != 42 || len(current.Connections) != 1 || current.Connections[0].Upload != 9 {
			t.Fatal("a failed poll changed the last usable result")
		}
	}
}

func TestConnectionPollMatchesJSONAcrossChanges(t *testing.T) {
	c, _ := New("http://127.0.0.1", "")
	const first = `{"id":"a","metadata":{"host":"東京","network":"tcp","destinationGeoIP":["JP"]},"upload":1,"download":2,"start":"one","chains":["A","B"]}`
	const second = `{"id":"b","metadata":{"network":"udp","other":{"upload":4,"download":7}},"upload":9,"download":4}`
	var previous []*traffic.Metrics
	for i, rows := range []string{
		first + "," + second,
		second + "," + strings.Replace(first, `"upload":1,"download":2`, `"upload":9007199254740993,"download":9223372036854775807`, 1),
		strings.Replace(first, "東京", "東京2", 1) + "," + strings.Replace(second, `"upload":4`, `"upload":5`, 1),
		strings.Replace(first, "one", "two", 1),
		strings.Replace(first, "one", "two", 1),
		`{"id":"a","metadata":{"network":"tcp"},"upload":5,"download":8,"Upload":7}`,
		`{"id":"a","metadata":{"network":"tcp"},"upload":6,"download":0,"Upload":7}`,
		`{"id":"a","metadata":{"network":"tcp"},"upload":1,"rule":"removed","download":0}`,
		`{"id":"a","metadata":{"network":"tcp"},"upload":3,"download":7}`,
		`{"metadata":{"network":"tcp"},"id":"a","download": 9,"upload":0}`,
		`{"id":"b","metadata":{"network":"udp"},"upload":-1,"download":null}`,
		"",
		first,
	} {
		raw := `{"memory":899,"connections":[` + rows + `],"downloadTotal":9007199254740993}`
		c.client.Transport = snapshotBody(raw)
		got, want := new(traffic.Metrics), new(traffic.Metrics)
		if err := c.Connections(t.Context(), got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(raw), want); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("poll %d differs from standard decoding: %+v, %v", i, got, err)
		}
		if i != 0 {
			got.Compare(previous[i-1], time.Unix(int64(i+1), 0))
		} else {
			got.Sampled = time.Unix(1, 0)
		}
		previous = append(previous, got)
	}
	frozen := previous[0].Connections[0]
	if frozen.Upload != 1 || frozen.Download != 2 || frozen.Metadata.Host != "東京" || frozen.DownloadRate != 0 {
		t.Fatal("a frozen row was changed by later polls")
	}
}

func TestConnectionCachePreservesOnlyMatchingData(t *testing.T) {
	c, _ := New("http://127.0.0.1", "")
	poll := func(rows string) *traffic.Metrics {
		t.Helper()
		c.client.Transport = snapshotBody(`{"connections":[` + rows + `]}`)
		snapshot := new(traffic.Metrics)
		if err := c.Connections(t.Context(), snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	const initial = `{"id":"one","metadata":{"processPath":"C:\\Program Files\\Test.exe"},"upload":9,"download":7,"start":"a"}`
	const other = `{"id":"other"}`
	old := poll(initial + "," + other)
	cached := c.connections.Load().rows["one"]
	changed := strings.Replace(initial, `:9,`, `:123456,`, 1)
	updated := poll(changed + "," + other)
	if cached == nil || c.connections.Load().rows["one"] != cached {
		t.Fatal("a counter change rebuilt the entire record")
	}
	if updated.Connections[0].Metadata.Process != "Test.exe" || updated.Connections[0].Metadata.Network != "tcp" {
		t.Fatal("a cached row lost default fields")
	}
	old.Sampled = time.Unix(1, 0)
	updated.Compare(old, old.Sampled.Add(time.Second))
	if updated.Connections[0].UploadRate != 123447 || old.Connections[0].Upload != 9 || cached.record.UploadRate != 0 {
		t.Fatal("per-sample rates leaked between snapshots")
	}
	poll(changed)
	if _, ok := c.connections.Load().rows["other"]; ok || c.connections.Load().rows["one"] != cached {
		t.Fatal("a shorter poll did not retain only the matching prefix")
	}
	poll(strings.Replace(initial, `"a"`, `"b"`, 1))
	if c.connections.Load().rows["one"] == cached {
		t.Fatal("reused stale session after the controller recycled an ID")
	}
	poll("")
	if len(c.connections.Load().rows) != 0 {
		t.Fatal("closed IDs retained in the controller cache")
	}
}

func TestStreamingControllerResponses(t *testing.T) {
	c, _ := New("http://127.0.0.1", "")
	c.client.Transport = snapshotBody(`{"rules":[{"index":1,"type":"Domain","payload":"東京","extra":{"hitCount":9007199254740993}}]}`)
	rules, err := c.Rules(t.Context())
	if err != nil || len(rules) != 1 || rules[0].Extra == nil || rules[0].Extra.HitCount != 9007199254740993 || rules[0].Payload != "東京" {
		t.Fatalf("rule changed: %+v, %v", rules, err)
	}
	for _, raw := range []string{`{"rules":[{}]}{}`, `{"rules":[{}]`, `{"rules":[{}]}` + strings.Repeat(" ", maxResponseSize)} {
		c.client.Transport = snapshotBody(raw)
		if rules, err := c.Rules(t.Context()); err == nil || rules != nil {
			t.Fatal("incomplete or oversized rules were published")
		}
	}
}

func TestBrowserReaderYieldsAndCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	prev := yieldDecode
	t.Cleanup(func() { yieldDecode = prev })
	yields := 0
	yieldDecode = func() { yields++ }
	r := responseBody(ctx, strings.NewReader(strings.Repeat("x", 40960))).(*browserReader)
	r.deadline = time.Time{}
	buf := make([]byte, 32768)
	if n, err := r.Read(buf); err != nil || n > 8192 || yields != 1 {
		t.Fatalf("read %d bytes after %d yields: %v", n, yields, err)
	}
	yieldDecode = cancel
	r.deadline = time.Time{}
	if n, err := r.Read(buf); err != context.Canceled || n != 0 {
		t.Fatalf("read continued after cancellation: %d, %v", n, err)
	}
}

func BenchmarkConnectionPoll(b *testing.B) {
	benchmarkPoll(b, false)
}

func BenchmarkChangingConnectionPoll(b *testing.B) {
	benchmarkPoll(b, true)
}

// LuCI does not advertise a length. Keep the previous snapshot alive and
// also exercise a poll in which every connection transfers data.
func benchmarkPoll(b *testing.B, changing bool) {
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
			original := snapshotBody(raw.String())
			updated := snapshotBody(strings.ReplaceAll(raw.String(), `"upload":23456,"download":3456789`, `"upload":123456,"download":4456789`))
			c.client.Transport = original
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
			toggle := false
			for b.Loop() {
				if changing {
					toggle = !toggle
					if toggle {
						c.client.Transport = updated
					} else {
						c.client.Transport = original
					}
				}
				next := poll()
				next.Compare(previous, time.Now())
				previous = next
			}
		})
	}
}
