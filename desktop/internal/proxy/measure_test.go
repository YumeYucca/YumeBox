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

package proxy

import "testing"

func TestMeasurementsGuardsAndMidBatchRequeue(t *testing.T) {
	var m Measurements
	// Must not panic when called before Enqueue or with nil snapshot.
	if got := m.Finish("n1", Measurement{Delay: 50}, nil); got != nil {
		t.Fatalf("expected nil snapshot, got %+v", got)
	}

	m.Enqueue([]Member{"a", "b"})
	first, ok := m.Next()
	if !ok || first != "a" {
		t.Fatalf("expected 'a', got %q (ok=%v)", first, ok)
	}
	second, ok := m.Next()
	if !ok || second != "b" {
		t.Fatalf("expected 'b', got %q (ok=%v)", second, ok)
	}
	// Finish 'a' while 'b' is still active.
	if snap := m.Finish("a", Measurement{Exit: "a", Delay: 40}, nil); snap != nil {
		t.Fatalf("expected nil while 'b' is still active")
	}
	// Re-enqueueing a group containing already-finished 'a' and pending 'b'
	// must re-queue 'a' instead of silently dropping it.
	m.Enqueue([]Member{"a", "b"})
	if !m.Pending("a") {
		t.Fatal("expected completed member 'a' to be re-queued mid-batch")
	}
	next, ok := m.Next()
	if !ok || next != "a" {
		t.Fatalf("expected 'a' to be popped again, got %q (ok=%v)", next, ok)
	}
}
