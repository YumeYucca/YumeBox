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

package panel

import (
	"strconv"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestLogBurstAndFrozenSnapshot(t *testing.T) {
	var buffer LogBuffer
	stamp := time.Unix(100, 0)
	for i := 0; i <= 300; i++ {
		buffer.Add(model.LogEntry{Time: stamp, Level: "warn", Message: strconv.Itoa(i)})
	}
	frozen := buffer.Drain(nil)
	if len(frozen) != 300 || frozen[0].Message != "1" || frozen[299].Message != "300" {
		t.Fatal("did not retain newest 300 entries")
	}
	buffer.Add(model.LogEntry{Time: stamp, Level: "fatal", Message: "Crash"})
	buffer.Add(model.LogEntry{Time: stamp, Level: "panic", Message: "Crash"})
	live := buffer.Drain(frozen)
	if frozen[0].Message != "1" || frozen[299].Message != "300" || live[0].Message != "3" {
		t.Fatal("mutated a frozen snapshot or failed to evict oldest entries")
	}
	rows := LogRows(live, nil, "内核日志", "error", " crASH ")
	if len(rows) != 2 || rows[0].Ordinal != 0 || rows[1].Ordinal != 1 || rows[0].Level != "error" {
		t.Fatalf("duplicate lines lost: %+v", rows)
	}
	events := []LogRow{{Time: stamp.Add(time.Second), Source: "event", Message: "new", Level: "warning"}}
	rows = LogRows(live, events, "内核日志", "warning", "")
	if len(rows) != 299 || rows[0].Message != "new" || rows[1].Message != "300" || rows[298].Message != "3" {
		t.Fatal("event order or warning normalization changed")
	}
}

func TestDisplayTime(t *testing.T) {
	stamp := time.Date(2025, 2, 3, 12, 34, 56, 123, time.FixedZone("+08", 8*3600))
	for input, want := range map[string]string{"": "", "0001-01-01T00:00:00Z": "", "unknown": "unknown", stamp.Format(time.RFC3339Nano): stamp.Local().Format(time.DateTime)} {
		if got := DisplayTime(input); got != want {
			t.Errorf("DisplayTime(%q) = %q; want %q", input, got, want)
		}
	}
}
