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
	"testing"
	"time"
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
