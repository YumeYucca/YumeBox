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
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollPage gives browser pages the same edge motion as the monitor lists
// while keeping the regular scroll view's draggable scrollbars.
func ScrollPage(content func(), attrs ...s.Attr) {
	withOverscroll(ui.NewScrollState(), func() ui.Element {
		return ui.ScrollView().Style(attrs...).Children(content)
	})
}

func scrollViewport(scroll *ui.ScrollState, build func() ui.Element) {
	withOverscroll(scroll, func() ui.Element { return build().Scrollbars(false) })
}

// The viewport clips the offset. Keep the scroll handler off the virtual
// list itself: installing one there would replace its native wheel handler.
func withOverscroll(scroll *ui.ScrollState, build func() ui.Element) {
	ctx := ui.Current()
	offset := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond, Precision: .1}})
	frame := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip))
	frame.Children(func() {
		build().TrackScroll(scroll).Style(
			s.Grow(1), s.MinHeight(0), s.MinWidth(0), ui.LivePose(ui.AnimatedPose{Y: offset}),
		)
	})

	var raw float32
	var touching bool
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
		if !touching {
			cancel = ctx.After(95*time.Millisecond, release)
		}
	}
	// Wait for the native wheel glide or touch fling to reach its edge.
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
		if touching {
			return false
		}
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

	// MyGo pans browser content directly, without sending wheel events.
	// Observe just the distance beyond the edge; it owns the pan and fling.
	if runtime.GOOS == "ios" || runtime.GOOS == "android" {
		return
	}
	var finger uint64
	var lastY, lastDelta float32
	var vertical bool
	var lastMove time.Time
	frame.OnTouch(func(t ui.Touch) {
		switch t.Phase {
		case ui.TouchBegan:
			if touching || ctx.Preferences().ReduceMotion || scroll.MaxY() <= 0 {
				return
			}
			pending = 0
			if raw != 0 {
				release()
			}
			touching, vertical, finger, lastY = true, false, t.ID, t.Y
			lastDelta = 0
		case ui.TouchMoved:
			if !touching || t.ID != finger {
				return
			}
			dy := t.Y - lastY
			lastY = t.Y
			if !vertical {
				dx, distance := absScroll(t.X-t.StartX), absScroll(t.Y-t.StartY)
				if max(dx, distance) < 8 {
					return
				}
				if dx > distance {
					touching = false
					return
				}
				vertical = true
				// MyGo uses this first move to lock the axis. Only an
				// outward drag that started at an edge can pull yet.
				if (dy > 0 && scroll.Y() > 0) || (dy < 0 && scroll.Y() < scroll.MaxY()) {
					return
				}
			}
			if dy == 0 || scroll.Scrolling() || scroll.MaxY() <= 0 || ctx.Preferences().ReduceMotion {
				return
			}
			lastDelta, lastMove = dy, ctx.Now()
			if raw*dy < 0 {
				release()
				return
			}
			next := scroll.Y() - dy
			if excess := min(scroll.MaxY(), max(0, next)) - next; excess != 0 {
				pull(excess, true)
			}
		case ui.TouchEnded, ui.TouchCanceled:
			if !touching || t.ID != finger {
				return
			}
			touching = false
			if raw != 0 {
				release()
			} else if lastDelta != 0 && t.Phase == ui.TouchEnded && ctx.Now().Sub(lastMove) < 100*time.Millisecond {
				// A quick release can reach the edge during native inertia.
				pending, precise = lastDelta*3, false
				expires = ctx.Now().Add(400 * time.Millisecond)
			}
		}
	})
}

func absScroll(v float32) float32 { return max(v, -v) }

func pageScrollView(key string, scroll *ui.ScrollState, content func()) {
	scrollViewport(scroll, func() ui.Element {
		return ui.ScrollView().Key(key).Children(content)
	})
}
