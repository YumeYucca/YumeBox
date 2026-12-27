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

// Package web is built into MyGo's browser backend by scripts/dashboard.py.
package web

// frameScale uses the timestamps of frames that the app requested. Long
// gaps are idle time, background throttling or startup, not slow animation.
type frameScale struct {
	android                 bool
	waitingForInput         bool
	touches                 int
	level                   int
	last, start, changed    float64
	frames, slow, bad, good int
	fast, missed120         int
	pending                 int
}

func (s *frameScale) observe(now float64) {
	if !s.android {
		return
	}
	dt := now - s.last
	s.last = now
	if dt <= 0 || dt > 100 || now < 1000 {
		s.start, s.frames, s.slow = now, 0, 0
		s.fast, s.missed120 = 0, 0
		s.bad, s.good, s.pending = 0, 0, 0
		return
	}
	if s.waitingForInput {
		// Wheel events can arrive at 30 Hz even when the GPU is idle.
		// Only charge time between consecutively requested frames.
		s.start += dt
		return
	}
	s.frames++
	if dt > 25 {
		s.slow++
	}
	// A 16.7 ms interval is smooth at 60 Hz but misses a frame at
	// 120 Hz. Use the tighter threshold only in a window with repeated
	// high-refresh timestamps, never from the device or browser name.
	const budget = 1000.0 / 120
	if dt <= 1.15*budget {
		s.fast++
	}
	if dt > 1.5*budget {
		s.missed120++
	}
	if now-s.start >= 2000 {
		if s.fast*3 >= s.frames {
			s.slow = s.missed120
		}
		switch {
		case s.slow*5 >= s.frames:
			s.bad++
			s.good = 0
		case s.slow*20 <= s.frames:
			s.good++
			s.bad = 0
		default:
			s.good, s.bad = 0, 0
		}
		s.start, s.frames, s.slow = now, 0, 0
		s.fast, s.missed120 = 0, 0
		if s.bad >= 2 && s.level < 3 {
			s.pending = 1
		} else if s.good >= 5 && s.level > 0 {
			s.pending = -1
		} else {
			s.pending = 0
		}
	}
	if s.pending != 0 && s.touches == 0 && now-s.changed >= 5000 {
		s.level += s.pending
		s.changed, s.pending, s.good, s.bad = now, 0, 0, 0
	}
}

func (s *frameScale) ratio(native float64, gpu bool) float64 {
	if !s.android {
		return native
	}
	if !gpu {
		return min(native, 1.5)
	}
	if s.level == 0 {
		return native
	}
	return min(native, 2.25-0.25*float64(s.level))
}
