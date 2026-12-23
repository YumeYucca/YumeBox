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

package ui

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The viewport clips the offset. Keep the scroll handler off the virtual
// list itself: installing one there would replace its native wheel handler.
func scrollViewport(scroll *ui.ScrollState, build func() ui.Element) {
	ctx := ui.Current()
	offset := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond, Precision: .1}})
	frame := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip))
	frame.Children(func() {
		build().Scrollbars(false).TrackScroll(scroll).Style(
			s.Grow(1), s.MinHeight(0), s.MinWidth(0), ui.LivePose(ui.AnimatedPose{Y: offset}),
		)
	})

	var raw float32
	var cancel func()
	stopTimer := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stopTimer)
	release := func() {
		stopTimer()
		raw = 0
		offset.Stop()
		offset.Set(0)
	}
	pull := func(delta float32, precise bool) {
		if !precise {
			delta *= .35
		}
		// Miuix's cubic damping curve, with a shorter travel on desktop.
		span := min(150, frame.Bounds().H*.4)
		if span <= 0 {
			return
		}
		if raw == 0 {
			// Invert the curve to take over a spring without jumping.
			at := offset.Peek()
			remaining := max(0, 1-3*absScroll(at)/span)
			raw = float32(math.Copysign(float64(span)*(1-math.Cbrt(float64(remaining))), float64(at)))
		}
		raw = min(span, max(-span, raw+delta))
		x := absScroll(raw) / span
		distance := raw * (1 - x + x*x/3)
		if precise {
			offset.Jump(distance)
		} else {
			offset.Animate(distance, ui.Animation{Duration: 75 * time.Millisecond, Ease: ui.EaseOut})
		}
		stopTimer()
		// A wheel and some touchpads send no end phase.
		cancel = ctx.After(95*time.Millisecond, release)
	}
	// A wheel notch can cross an edge during the native scroll glide.
	// Only apply its unused distance once the view actually reaches that edge.
	var pending float32
	var precise bool
	var expires time.Time
	ui.Watch(func() int {
		if scroll.MaxY() <= 0 {
			return 0
		}
		if scroll.Y() <= .5 {
			return 1
		}
		if scroll.Y() >= scroll.MaxY()-.5 {
			return -1
		}
		return 0
	}, func(edge, _ int) {
		if edge == 0 {
			return
		}
		if pending*float32(edge) > 0 && ctx.Now().Before(expires) && !ctx.Preferences().ReduceMotion {
			pull(pending, precise)
		}
		pending = 0
	})
	frame.OnScroll(func(ev ui.ScrollEvent) bool {
		pending = 0
		if ev.Phase == ui.ScrollEnded || ev.Phase == ui.ScrollCanceled {
			if raw != 0 {
				release()
			}
			return false
		}
		if ev.DY == 0 || ev.Mods != 0 || absScroll(ev.DX) > absScroll(ev.DY) || ctx.Preferences().ReduceMotion {
			return false
		}
		y, limit := scroll.Y(), scroll.MaxY()
		if limit <= 0 || scroll.Scrolling() {
			return false
		}
		if raw*ev.DY > 0 {
			if ev.Precise && absScroll(ev.DY) < absScroll(raw) {
				pull(-ev.DY, true)
				return true
			}
			release()
			return false
		}
		// Do not start another pull for every inertial event after release.
		if ev.Momentum {
			return false
		}
		remaining := y
		if ev.DY > 0 {
			remaining = limit - y
		}
		if remaining <= .5 {
			pull(-ev.DY, ev.Precise)
			return true
		}
		if absScroll(ev.DY) > remaining {
			pending = min(limit, max(0, y+ev.DY)) - (y + ev.DY)
			precise = ev.Precise
			expires = ctx.Now().Add(200 * time.Millisecond)
		}
		return false
	})
}

func absScroll(v float32) float32 { return max(v, -v) }

func pageScrollView(key string, scroll *ui.ScrollState, content func()) {
	scrollViewport(scroll, func() ui.Element {
		return ui.ScrollView().Key(key).Children(content)
	})
}
