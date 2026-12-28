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

package traffic

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
)

func TestMetricsBoundsNoPanic(t *testing.T) {
	m := &Metrics{}
	m.Compare(nil, time.Now())
	if cols := m.Columns(time.Minute, 0); cols != nil {
		t.Fatalf("expected nil for n=0, got %+v", cols)
	}
	if cols := m.Columns(time.Minute, -5); cols != nil {
		t.Fatalf("expected nil for n=-5, got %+v", cols)
	}
}

func TestCompareClosedHistoryPreservesFrozenSnapshots(t *testing.T) {
	at := time.Unix(1_700_000_000, 0)
	old := Metrics{
		Sampled: at,
		Connections: []connection.Record{
			{ID: "close-first", Start: "original", Upload: 11, Download: 20, UploadRate: 7, DownloadRate: 9},
			{ID: "close-second", Start: "original", Upload: 12, Download: 25, UploadRate: 8, DownloadRate: 10},
			{ID: "live", Start: "original", Upload: 20, Download: 40, UploadRate: 2, DownloadRate: 4},
			{ID: "reused", Start: "original", Upload: 30, Download: 60, UploadRate: 3, DownloadRate: 6},
		},
		Closed: make([]connection.Record, 500, 502),
	}
	for i := range old.Closed {
		old.Closed[i] = connection.Record{ID: fmt.Sprintf("history-%03d", i)}
	}

	frozen := Metrics{Connections: slices.Clone(old.Connections)}
	for i := range frozen.Connections {
		frozen.Connections[i].Upload += 2
		frozen.Connections[i].Download += 4
	}
	frozen.Compare(&old, at.Add(time.Second))
	assertClosedHistory(t, frozen.Closed, old.Closed)
	frozenOpen := slices.Clone(frozen.Connections)
	if got := frozenOpen[0]; got.UploadRate != 2 || got.DownloadRate != 4 {
		t.Fatalf("first comparison rates = (%d, %d), want (2, 4)", got.UploadRate, got.DownloadRate)
	}

	next := Metrics{Connections: []connection.Record{
		{ID: "reused", Start: "new", Upload: 130, Download: 160},
		{ID: "live", Start: "original", Upload: 42, Download: 52},
	}}
	next.Compare(&frozen, at.Add(3*time.Second))
	wantClosed := make([]connection.Record, 0, 500)
	for _, closed := range frozenOpen[:2] {
		closed.UploadRate, closed.DownloadRate = 0, 0
		wantClosed = append(wantClosed, closed)
	}
	wantClosed = append(wantClosed, old.Closed[:498]...)
	assertClosedHistory(t, next.Closed, wantClosed)
	if got := next.Connections[0]; got.UploadRate != 0 || got.DownloadRate != 0 {
		t.Fatalf("reused ID carried rates across different start times: %+v", got)
	}
	if got := next.Connections[1]; got.UploadRate != 10 || got.DownloadRate != 4 {
		t.Fatalf("live connection rates = (%d, %d), want (10, 4)", got.UploadRate, got.DownloadRate)
	}

	for i, r := range frozen.Connections {
		want := frozenOpen[i]
		if r.ID != want.ID || r.Upload != want.Upload || r.Download != want.Download || r.UploadRate != want.UploadRate || r.DownloadRate != want.DownloadRate {
			t.Fatalf("frozen connection %d changed: got %+v, want %+v", i, r, want)
		}
	}
	for i, closed := range old.Closed {
		if want := fmt.Sprintf("history-%03d", i); closed.ID != want {
			t.Fatalf("old history at %d = %q, want %q", i, closed.ID, want)
		}
	}
	assertClosedHistory(t, frozen.Closed, old.Closed)
}

func TestCompareClosedHistoryLimit(t *testing.T) {
	at := time.Unix(1_700_000_000, 0)
	records := make([]connection.Record, 503)
	for i := range records {
		records[i].ID = fmt.Sprintf("record-%03d", i)
	}
	for _, tc := range []struct {
		name string
		old  Metrics
	}{
		{"existing", Metrics{Sampled: at, Closed: records}},
		{"new", Metrics{Sampled: at, Connections: records, Closed: []connection.Record{{ID: "older"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var next Metrics
			next.Compare(&tc.old, at.Add(time.Second))
			assertClosedHistory(t, next.Closed, records[:500])
		})
	}
}

func assertClosedHistory(t *testing.T, got, want []connection.Record) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("closed history length = %d, want %d", len(got), len(want))
	}
	for i, r := range got {
		if w := want[i]; r.ID != w.ID || r.Start != w.Start || r.Upload != w.Upload || r.Download != w.Download || r.UploadRate != w.UploadRate || r.DownloadRate != w.DownloadRate {
			t.Fatalf("closed record %d = %+v, want %+v", i, r, w)
		}
	}
}

func TestFormatBytesAtUnitBoundaries(t *testing.T) {
	for _, n := range []int64{-1, 0, 1, 1023, 1024, 1280, 4095, 1048575, 1 << 20, 1 << 30, 1 << 40, 1<<63 - 1} {
		scale, unit := ByteScale(n)
		if got, want := FormatBytes(n), fmt.Sprintf("%.1f %s", float64(n)/scale, unit); got != want {
			t.Fatalf("FormatBytes(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestCompareMixedPrefixAndReorderedSuffix(t *testing.T) {
	at := time.Unix(1_700_000_000, 0)
	old := Metrics{Sampled: at, Connections: []connection.Record{
		{ID: "a", Upload: 3}, {ID: "b", Download: 9, Start: "one"}, {ID: "c", Download: 4}, {ID: "d", Upload: 8}, {ID: "e", Upload: 12},
	}}
	next := Metrics{Connections: []connection.Record{
		{ID: "a", Upload: 7}, {ID: "b", Download: 14, Start: "two"}, {ID: "e", Upload: 18}, {ID: "c", Download: 7}, {ID: "f", Upload: 9},
	}}
	next.Compare(&old, at.Add(500*time.Millisecond))
	if next.Connections[0].UploadRate != 8 || next.Connections[1].DownloadRate != 0 ||
		next.Connections[2].UploadRate != 12 || next.Connections[3].DownloadRate != 6 || next.Connections[4].UploadRate != 0 {
		t.Fatal("prefix and shuffled suffix did not match by ID and start time")
	}
	assertClosedHistory(t, next.Closed, old.Connections[3:4])
}

func TestCompareCloseBetweenStableRows(t *testing.T) {
	at := time.Unix(1_700_000_000, 0)
	old := Metrics{Sampled: at, Connections: []connection.Record{
		{ID: "a", Upload: 11}, {ID: "b"}, {ID: "c", Download: 4}, {ID: "d", Start: "old"},
	}}
	next := Metrics{Connections: []connection.Record{
		{ID: "a", Upload: 18}, {ID: "c", Download: 13}, {ID: "d", Start: "new", Upload: 10},
	}}
	next.Compare(&old, at.Add(time.Second))
	assertClosedHistory(t, next.Closed, old.Connections[1:2])
	if next.Connections[0].UploadRate != 7 || next.Connections[1].DownloadRate != 9 || next.Connections[2].UploadRate != 0 {
		t.Fatal("closing a middle row lost rates or carried them over to a different session")
	}
}

func BenchmarkCompare(b *testing.B) {
	at := time.Unix(1_700_000_000, 0)
	now := at.Add(time.Second)
	for _, n := range []int{100, 1000} {
		for _, tc := range []struct {
			name            string
			history, closed int
		}{
			{"stable-empty", 0, 0},
			{"stable-100-history", 100, 0},
			{"stable-500-history", 500, 0},
			{"two-closes-500-history", 500, 2},
		} {
			b.Run(fmt.Sprintf("%d/%s", n, tc.name), func(b *testing.B) {
				previous := Metrics{Sampled: at, Connections: make([]connection.Record, n), Closed: make([]connection.Record, tc.history)}
				for i := range previous.Connections {
					previous.Connections[i] = connection.Record{ID: fmt.Sprintf("active-%04d", i), Start: "same", Upload: 100, Download: 200}
				}
				for i := range previous.Closed {
					previous.Closed[i] = connection.Record{ID: fmt.Sprintf("closed-%04d", i)}
				}
				current := slices.Clone(previous.Connections[tc.closed:])
				for i := range current {
					current[i].Upload += 15
					current[i].Download += 25
				}
				b.ReportAllocs()
				for b.Loop() {
					next := Metrics{Connections: current}
					next.Compare(&previous, now)
				}
			})
		}
	}
}
