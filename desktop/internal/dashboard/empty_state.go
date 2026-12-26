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

package dashboard

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmptyScene picks the illustration of an EmptyState, as Yumehub's
// EmptyState does: Inbox for empty collections, Search for filtered or
// searched results, Done for completed lists and Offline for network
// failures.
type EmptyScene uint8

const (
	EmptySceneInbox EmptyScene = iota
	EmptySceneSearch
	EmptySceneDone
	EmptySceneOffline
)

// emptyFace is one path of the illustration. fill and stroke name palette
// colors: line, faint, accent, glass, hole, left, right, top and
// accent-side; "none" paints none.
type emptyFace struct {
	data     string
	fill     string
	stroke   string
	dashed   bool
	ring     bool
	clipData string
}

type emptyPoint struct{ x, y float32 }

type emptySub struct {
	pts    []emptyPoint
	closed bool
}

type emptyArt struct {
	face emptyFace
	subs []emptySub
	clip []emptySub
}

// The illustration is drawn on a 156×130 grid inside a 168×140 view,
// translated by (78, 36), as Yumehub's EmptyStateIllustration.
const emptyScale = 14.0 / 13.0

var (
	emptyTileShapes = emptyFaces([]emptyFace{
		{"M-72.75 48.3 L0 90.3 L0 84 L-72.75 42 Z", "left", "line", false, false, ""},
		{"M72.75 48.3 L0 90.3 L0 84 L72.75 42 Z", "right", "line", false, false, ""},
		{"M0 0 L72.75 42 L0 84 L-72.75 42 Z", "top", "line", false, false, ""},
		{"M24.25 14 L-48.5 56", "none", "faint", false, false, ""},
		{"M-24.25 14 L48.5 56", "none", "faint", false, false, ""},
		{"M48.5 28 L-24.25 70", "none", "faint", false, false, ""},
		{"M-48.5 28 L24.25 70", "none", "faint", false, false, ""},
	})
	emptyInboxShapes = emptyFaces([]emptyFace{
		{"M-41.22 42 L0 65.8 L0 54.6 L-41.22 30.8 Z", "left", "line", false, false, ""},
		{"M41.22 42 L0 65.8 L0 54.6 L41.22 30.8 Z", "right", "line", false, false, ""},
		{"M0 7 L41.22 30.8 L0 54.6 L-41.22 30.8 Z M0 11.2 L33.95 30.8 L0 50.4 L-33.95 30.8 Z", "top", "line", false, true, ""},
		{"M0 18.9 L33.95 38.5 L0 58.1 L-33.95 38.5 Z", "hole", "faint", false, false, "M0 11.2 L33.95 30.8 L0 50.4 L-33.95 30.8 Z"},
		{"M0 11.2 L-33.95 30.8 L-33.95 38.5 L0 18.9 Z", "right", "line", false, false, "M0 11.2 L33.95 30.8 L0 50.4 L-33.95 30.8 Z"},
		{"M0 11.2 L33.95 30.8 L33.95 38.5 L0 18.9 Z", "left", "line", false, false, "M0 11.2 L33.95 30.8 L0 50.4 L-33.95 30.8 Z"},
		{"M-29.7 16.45 L-5.46 30.45 L-5.46 29.61 L-29.7 15.61 Z", "left", "line", false, false, ""},
		{"M24.85 12.95 L-5.46 30.45 L-5.46 29.61 L24.85 12.11 Z", "right", "line", false, false, ""},
		{"M0.61 -1.89 L24.85 12.11 L-5.46 29.61 L-29.7 15.61 Z", "top", "line", false, false, ""},
		{"M-1.21 4.06 L14.55 13.16", "none", "accent", false, false, ""},
		{"M-7.27 7.56 L8.49 16.66", "none", "accent", false, false, ""},
		{"M-13.34 11.06 L-4.24 16.31", "none", "accent", false, false, ""},
	})
	emptySearchShapes = emptyFaces([]emptyFace{
		{"M-12.73 19.95 L38.19 49.35 L38.19 47.95 L-12.73 18.55 Z", "none", "line", true, false, ""},
		{"M50.92 42 L38.19 49.35 L38.19 47.95 L50.92 40.6 Z", "none", "line", true, false, ""},
		{"M0 11.2 L50.92 40.6 L38.19 47.95 L-12.73 18.55 Z", "none", "line", true, false, ""},
		{"M-30.31 30.1 L20.61 59.5 L20.61 58.1 L-30.31 28.7 Z", "none", "line", true, false, ""},
		{"M33.34 52.15 L20.61 59.5 L20.61 58.1 L33.34 50.75 Z", "none", "line", true, false, ""},
		{"M-17.58 21.35 L33.34 50.75 L20.61 58.1 L-30.31 28.7 Z", "none", "line", true, false, ""},
		{"M-47.89 40.25 L-7.88 63.35 L-7.88 61.95 L-47.89 38.85 Z", "none", "line", true, false, ""},
		{"M4.85 56 L-7.88 63.35 L-7.88 61.95 L4.85 54.6 Z", "none", "line", true, false, ""},
		{"M-35.16 31.5 L4.85 54.6 L-7.88 61.95 L-47.89 38.85 Z", "none", "line", true, false, ""},
		{"M18.34 29.03 L30.3 42.7 L25.84 45.3 L13.87 31.64 Z", "right", "line", false, false, ""},
		{"M21.47 16.1 L21.32 14.2 L20.86 12.33 L20.11 10.53 L19.08 8.82 L17.78 7.24 L16.25 5.8 L14.49 4.55 L12.55 3.49 L10.46 2.65 L8.25 2.04 L5.96 1.66 L3.64 1.54 L1.31 1.66 L-0.98 2.04 L-3.19 2.65 L-5.28 3.49 L-7.22 4.55 L-8.97 5.8 L-10.51 7.24 L-11.81 8.82 L-12.84 10.53 L-13.59 12.33 L-14.04 14.2 L-14.19 16.1 L-14.04 18 L-13.59 19.87 L-12.84 21.67 L-11.81 23.38 L-10.51 24.96 L-8.97 26.4 L-7.22 27.65 L-5.28 28.71 L-3.19 29.55 L-0.98 30.16 L1.31 30.54 L3.64 30.66 L5.96 30.54 L8.25 30.16 L10.46 29.55 L12.55 28.71 L14.49 27.65 L16.25 26.4 L17.78 24.96 L19.08 23.38 L20.11 21.67 L20.86 19.87 L21.32 18 Z", "glass", "faint", false, false, ""},
		{"M25.93 16.1 L25.74 13.72 L25.17 11.39 L24.23 9.14 L22.94 7 L21.32 5.02 L19.4 3.23 L17.21 1.66 L14.78 0.34 L12.17 -0.71 L9.41 -1.48 L6.55 -1.94 L3.64 -2.1 L0.73 -1.94 L-2.13 -1.48 L-4.89 -0.71 L-7.51 0.34 L-9.93 1.66 L-12.12 3.23 L-14.05 5.02 L-15.67 7 L-16.96 9.14 L-17.89 11.39 L-18.46 13.72 L-18.65 16.1 L-18.46 18.48 L-17.89 20.81 L-16.96 23.06 L-15.67 25.2 L-14.05 27.18 L-12.12 28.97 L-9.93 30.54 L-7.51 31.86 L-4.89 32.91 L-2.13 33.68 L0.73 34.14 L3.64 34.3 L6.55 34.14 L9.41 33.68 L12.17 32.91 L14.78 31.86 L17.21 30.54 L19.4 28.97 L21.32 27.18 L22.94 25.2 L24.23 23.06 L25.17 20.81 L25.74 18.48 Z M21.47 16.1 L21.32 14.2 L20.86 12.33 L20.11 10.53 L19.08 8.82 L17.78 7.24 L16.25 5.8 L14.49 4.55 L12.55 3.49 L10.46 2.65 L8.25 2.04 L5.96 1.66 L3.64 1.54 L1.31 1.66 L-0.98 2.04 L-3.19 2.65 L-5.28 3.49 L-7.22 4.55 L-8.97 5.8 L-10.51 7.24 L-11.81 8.82 L-12.84 10.53 L-13.59 12.33 L-14.04 14.2 L-14.19 16.1 L-14.04 18 L-13.59 19.87 L-12.84 21.67 L-11.81 23.38 L-10.51 24.96 L-8.97 26.4 L-7.22 27.65 L-5.28 28.71 L-3.19 29.55 L-0.98 30.16 L1.31 30.54 L3.64 30.66 L5.96 30.54 L8.25 30.16 L10.46 29.55 L12.55 28.71 L14.49 27.65 L16.25 26.4 L17.78 24.96 L19.08 23.38 L20.11 21.67 L20.86 19.87 L21.32 18 Z", "left", "accent", false, true, ""},
	})
	emptyDoneShapes = emptyFaces([]emptyFace{
		{"M-41.22 42 L0 65.8 L0 58.1 L-41.22 34.3 Z", "left", "line", false, false, ""},
		{"M41.22 42 L0 65.8 L0 58.1 L41.22 34.3 Z", "right", "line", false, false, ""},
		{"M0 10.5 L41.22 34.3 L0 58.1 L-41.22 34.3 Z", "top", "line", false, false, ""},
		{"M-19.91 9.96 L-7.63 20.54 L26 -6.91 L32.3 -1.77 L-7.8 30.98 L-26.38 14.96 Z", "accent-side", "accent", false, false, ""},
		{"M-19.91 9.96 L-7.63 20.54 L-7.63 25.02 L-19.91 14.44 Z", "accent-side", "accent", false, false, ""},
		{"M-7.63 20.54 L26 -6.91 L26 -2.43 L-7.63 25.02 Z", "accent-side", "accent", false, false, ""},
		{"M26 -6.91 L32.3 -1.77 L32.3 2.71 L26 -2.43 Z", "accent-side", "accent", false, false, ""},
		{"M-26.38 14.96 L-19.91 9.96 L-19.91 14.44 L-26.38 19.44 Z", "accent-side", "accent", false, false, ""},
		{"M-19.91 14.44 L-7.63 25.02 L26 -2.43 L32.3 2.71 L-7.8 35.46 L-26.38 19.44 Z", "accent", "accent", false, false, ""},
	})
	emptyOfflineShapes = emptyFaces([]emptyFace{
		{"M10.91 37.1 L38.8 53.2 L38.8 25.2 L10.91 9.1 Z", "left", "line", false, false, ""},
		{"M56.98 42.7 L38.8 53.2 L38.8 25.2 L56.98 14.7 Z", "right", "line", false, false, ""},
		{"M29.1 -1.4 L56.98 14.7 L38.8 25.2 L10.91 9.1 Z", "top", "line", false, false, ""},
		{"M18.79 30.45 L21.22 31.85 L21.22 26.25 L18.79 24.85 Z", "hole", "line", false, false, ""},
		{"M28.49 36.05 L30.92 37.45 L30.92 31.85 L28.49 30.45 Z", "hole", "line", false, false, ""},
		{"M-0.61 40.25 L11.52 33.25", "none", "accent", false, false, ""},
		{"M9.09 45.85 L21.22 38.85", "none", "accent", false, false, ""},
		{"M-19.4 60.2 L-1.21 70.7 L-1.21 48.3 L-19.4 37.8 Z", "left", "line", false, false, ""},
		{"M13.34 62.3 L-1.21 70.7 L-1.21 48.3 L13.34 39.9 Z", "right", "line", false, false, ""},
		{"M-4.85 29.4 L13.34 39.9 L-1.21 48.3 L-19.4 37.8 Z", "top", "line", false, false, ""},
		{"M-10.31 57.75 L-15.16 67.83 L-30.31 60.48 L-38.19 49.63 L-55.77 42.98", "none", "line", false, false, ""},
	})
)

// emptyFaces parses the M/L/Z paths of the illustration, moving them from
// the 156×130 grid to the 168×140 box as Yumehub does: translate(78, 36)
// then scale(14/13).
func emptyFaces(list []emptyFace) []emptyArt {
	arts := make([]emptyArt, len(list))
	for i := range list {
		f := &list[i]
		art := emptyArt{face: *f, subs: emptyParse(f.data)}
		if f.clipData != "" {
			art.clip = emptyParse(f.clipData)
		}
		arts[i] = art
	}
	return arts
}

func emptyParse(data string) []emptySub {
	fields := strings.Fields(data)
	var subs []emptySub
	cmd := byte('M')
	for i := 0; i < len(fields); {
		tok := fields[i]
		if tok[0] == 'M' || tok[0] == 'L' || tok[0] == 'Z' {
			cmd = tok[0]
			if cmd == 'Z' {
				if len(subs) > 0 {
					subs[len(subs)-1].closed = true
				}
				i++
				cmd = 'M'
				continue
			}
			if len(tok) > 1 {
				tok = tok[1:]
			} else {
				i++
				if i >= len(fields) {
					break
				}
				tok = fields[i]
			}
		}
		if i+1 >= len(fields) {
			break
		}
		x, err := strconv.ParseFloat(tok, 32)
		if err != nil {
			i++
			continue
		}
		y, err := strconv.ParseFloat(fields[i+1], 32)
		if err != nil {
			i++
			continue
		}
		i += 2
		pt := emptyPoint{(float32(x) + 78) * emptyScale, (float32(y) + 36) * emptyScale}
		if cmd == 'M' {
			subs = append(subs, emptySub{pts: []emptyPoint{pt}})
			cmd = 'L'
		} else if len(subs) > 0 {
			subs[len(subs)-1].pts = append(subs[len(subs)-1].pts, pt)
		}
	}
	return subs
}

func emptyPath(subs []emptySub, ox, oy float32, trimTo float32) *ui.Path {
	p := &ui.Path{}
	for _, sub := range subs {
		if len(sub.pts) == 0 {
			continue
		}
		p.MoveTo(sub.pts[0].x+ox, sub.pts[0].y+oy)
		for _, pt := range sub.pts[1:] {
			p.LineTo(pt.x+ox, pt.y+oy)
		}
		if sub.closed {
			p.Close()
		}
	}
	if trimTo > 0 && trimTo < 1 {
		p.Trim(0, trimTo)
	}
	return p
}

func (f *emptyArt) pathAt(ox, oy float32) *ui.Path {
	p := emptyPath(f.subs, ox, oy, -1)
	if f.face.ring {
		p.FillRule(ui.EvenOdd)
	}
	if f.face.dashed {
		p.Dash(0, 2*emptyScale, 2.5*emptyScale)
	}
	return p
}

func (f *emptyArt) trimAt(ox, oy, to float32) *ui.Path {
	p := emptyPath(f.subs, ox, oy, to)
	if f.face.ring {
		p.FillRule(ui.EvenOdd)
	}
	return p
}

func (f *emptyArt) clipAt(ox, oy float32) *ui.Path {
	return emptyPath(f.clip, ox, oy, -1)
}

type emptyColors struct {
	faintLine, normalLine     s.Color
	glass, accent, accentSide s.Color
	hole, right, left, top    s.Color
	accentLine                s.Color
}

func emptyColorsFor(pal *Palette, bg s.Color) emptyColors {
	fg, accent := pal.Text, pal.Accent
	mix := func(t float32) s.Color { return bg.Mix(fg, t) }
	withAccent := func(t float32) s.Color { return bg.Mix(accent, t) }
	return emptyColors{
		faintLine:  mix(0.20),
		normalLine: mix(0.46),
		glass:      withAccent(0.07),
		accent:     withAccent(0.16),
		accentSide: withAccent(0.32),
		hole:       mix(0.16),
		right:      mix(0.12),
		left:       mix(0.07),
		top:        mix(0.03),
		accentLine: accent,
	}
}

func (f *emptyArt) strokeWidth() float32 {
	width := float32(1)
	if f.face.stroke == "accent" && f.face.fill == "none" {
		width = 1.5
	}
	return width * emptyScale
}

func (f *emptyArt) lineColor(c emptyColors) s.Color {
	switch f.face.stroke {
	case "accent":
		return c.accentLine
	case "faint":
		return c.faintLine
	}
	return c.normalLine
}

func (f *emptyArt) fillColor(c emptyColors) s.Color {
	switch f.face.fill {
	case "glass":
		return c.glass
	case "accent":
		return c.accent
	case "accent-side":
		return c.accentSide
	case "hole":
		return c.hole
	case "right":
		return c.right
	case "left":
		return c.left
	}
	return c.top
}

var emptyEase = ui.CubicBezier(0.65, 0, 0.35, 1)

func emptySceneFaces(scene EmptyScene) []emptyArt {
	switch scene {
	case EmptySceneSearch:
		return emptySearchShapes
	case EmptySceneDone:
		return emptyDoneShapes
	case EmptySceneOffline:
		return emptyOfflineShapes
	}
	return emptyInboxShapes
}

func emptySceneDuration(scene EmptyScene) float32 {
	last := 11
	switch scene {
	case EmptySceneDone:
		last = 8
	case EmptySceneOffline:
		last = 10
	}
	return 640 + float32(min(last*34, 560))
}

// EmptyStates holds the current page animations across remounts.
type EmptyStates struct{ Anims map[string]*EmptyAnim }

// EmptyAnim is the entrance animation of one EmptyState illustration:
// the tile draws over 844 ms, then the scene draws after a short delay.
type EmptyAnim struct {
	started      time.Time
	unmountedAt  time.Time
	mounted      bool
	scene        EmptyScene
	sceneStarted time.Time
	tileDone     bool
}

func (a *EmptyStates) emptyAnimFor(key string, scene EmptyScene, now time.Time) *EmptyAnim {
	if a.Anims == nil {
		a.Anims = map[string]*EmptyAnim{}
	}
	anim := a.Anims[key]
	if anim == nil || (!anim.mounted && !anim.unmountedAt.IsZero() && now.Sub(anim.unmountedAt) > 500*time.Millisecond) {
		anim = &EmptyAnim{started: now, mounted: true, scene: scene, sceneStarted: now.Add(260 * time.Millisecond)}
		a.Anims[key] = anim
	} else {
		anim.mounted = true
		anim.unmountedAt = time.Time{}
		if anim.scene != scene {
			delay := 260 * time.Millisecond
			if anim.tileDone {
				delay = 160 * time.Millisecond
			}
			anim.scene = scene
			anim.sceneStarted = now.Add(delay)
		}
	}
	return anim
}

func (a *EmptyAnim) clocks(now time.Time, scene EmptyScene) (tile, sceneClock float32, done bool) {
	tile = min(max(float32(now.Sub(a.started).Milliseconds()), 0), 844)
	if tile >= 844 {
		a.tileDone = true
	}
	sceneClock = max(float32(now.Sub(a.sceneStarted).Milliseconds()), 0)
	done = tile >= 844 && sceneClock >= emptySceneDuration(scene)
	return tile, sceneClock, done
}

func drawEmptyFaces(p *ui.Painter, list []emptyArt, clock float32, colors emptyColors, ox, oy float32) {
	for i := range list {
		face := &list[i]
		elapsed := clock - float32(min(i*34, 560))
		if elapsed <= 0 {
			continue
		}
		t := emptyEase(min(elapsed/640, 1))
		line := face.lineColor(colors)
		path := face.pathAt(ox, oy)
		paint := func() {
			if face.face.fill != "none" && t > 0.62 {
				alpha := min(max((t-0.62)/0.38, 0), 1)
				p.FillPath(path, face.fillColor(colors).Alpha(alpha))
			}
			if face.face.dashed || t >= 0.62 {
				alpha := float32(1)
				if face.face.dashed {
					alpha = min(elapsed/420, 1)
				}
				p.StrokePath(path, face.strokeWidth(), line.Alpha(alpha))
			} else {
				p.StrokePath(face.trimAt(ox, oy, t/0.62), face.strokeWidth(), line)
			}
		}
		if len(face.clip) == 0 {
			paint()
		} else {
			p.ClipPath(face.clipAt(ox, oy), paint)
		}
	}
}

// emptyState renders Yumehub's EmptyState: a 168×140 animated isometric
// illustration, a centred title, optional description and optional action,
// with 8 dp between them. It fills the available width, padding the sides
// by 24 dp. Use Fill for an empty page that should centre itself
// in the remaining height.
func (a *EmptyStates) emptyState(pal *Palette, bg s.Color, key string, scene EmptyScene, title, description string, action func() ui.Element) ui.Element {
	ui.OnCleanup(func() {
		if anim := a.Anims[key]; anim != nil {
			anim.mounted = false
			anim.unmountedAt = time.Now()
		}
	})
	return ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 24), s.Gap(8)).Children(func() {
		ui.Box().Key("empty-art-"+key).Style(s.Width(168), s.Height(140), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
			now := p.Now()
			anim := a.emptyAnimFor(key, scene, now)
			tileClock, sceneClock, done := anim.clocks(now, scene)
			if p.ReduceMotion() {
				tileClock, sceneClock, done = 844, emptySceneDuration(scene), true
			}
			if !done {
				p.AnimationFrame()
			}
			colors := emptyColorsFor(pal, bg)
			drawEmptyFaces(p, emptyTileShapes, tileClock, colors, r.X, r.Y)
			drawEmptyFaces(p, emptySceneFaces(scene), sceneClock, colors, r.X, r.Y)
		})
		ui.Text(title).Style(s.FontSize(fontPx(15)), s.FontWeight(600), s.TextColor(pal.Text), s.TextAlign(s.Center))
		if description != "" {
			ui.Text(description).Style(s.FontSize(fontPx(13)), s.TextColor(pal.TextMuted), s.TextAlign(s.Center), s.LineHeight(1.35))
		}
		if action != nil {
			action()
		}
	})
}

// Fill centres emptyState in the available height, with Yumehub's
// -0.1 vertical bias (slightly above the middle).
func (a *EmptyStates) Fill(pal *Palette, bg s.Color, key string, scene EmptyScene, title, description string, action func() ui.Element) ui.Element {
	return ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Spacer().Style(s.Grow(0.9))
		a.emptyState(pal, bg, key, scene, title, description, action)
		ui.Spacer().Style(s.Grow(1.1))
	})
}
