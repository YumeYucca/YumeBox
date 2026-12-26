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

package web

import "testing"

func TestScaleHysteresis(t *testing.T) {
	s := frameScale{android: true, touches: 1}
	for now := 1000.; now <= 6500; now += 40 {
		s.observe(now)
	}
	if s.ratio(3.25, true) != 3.25 {
		t.Fatal("changed mid-gesture")
	}
	s.touches = 0
	s.observe(6540)
	if s.ratio(3.25, true) != 2 {
		t.Fatal("missed sustained drops")
	}
	for now := 6580.; now <= 18000; now += 40 {
		s.observe(now)
	}
	if s.ratio(3.25, true) != 1.5 || s.ratio(1, true) != 1 {
		t.Fatal("invalid floor")
	}
	for now := 18016.; now <= 29200; now += 16 {
		s.observe(now)
	}
	if s.ratio(3.25, true) != 1.75 {
		t.Fatal("did not recover one level")
	}
	for now := 30000.; now <= 60000; now += 1000 {
		s.observe(now)
	}
	if s.ratio(3.25, true) != 1.75 {
		t.Fatal("counted idle frames")
	}
	if s.ratio(3.25, false) != 1.5 {
		t.Fatal("software drawing uncapped")
	}
	s.android = false
	if s.ratio(3.25, false) != 3.25 {
		t.Fatal("changed desktop scale")
	}
}
