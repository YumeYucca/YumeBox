// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) backdrop() {
	ui.DynamicOn(func() struct {
		C storage.Settings
		P *artwork
	} {
		return struct {
			C storage.Settings
			P *artwork
		}{a.cfg.Get(), a.picture.Get()}
	}, func(v struct {
		C storage.Settings
		P *artwork
	}) {
		a.glassLayer(v.C, v.P)
	})
}

func (a *workspace) glassLayer(cfg storage.Settings, pic *artwork) {
	ui.Box().Style(overlay, s.Background(s.Hex("#364b64"))).Children(func() {
		if cfg.Flat {
			return
		}
		toned := pic.toned(cfg.Appearance)
		a.art(cfg, func() *ui.Bitmap { return toned })
		if cfg.Blur > 0 {
			ui.Box().Style(overlay).Material(glass.Blur{Radius: float32(cfg.Blur)})
		}
		if !cfg.NoLens {
			ui.Box().Style(overlay).Material(glass.Glass{Style: glass.Clear, Clarity: float32(cfg.Clarity)})
		}
		tint := s.Hex("#172842")
		opacity := float32(.56 - cfg.Brightness*.1)
		switch cfg.Blend {
		case "None":
			opacity -= .28
		case "InfoThin":
			tint = s.Hex("#172031")
			opacity -= .13
		case "InfoRegular":
			tint = s.Hex("#172031")
		case "ColoredThin":
			opacity -= .17
		case "ColoredRegular":
			opacity -= .09
		case "PuredRegular":
			tint = s.Hex("#292735")
		case "PuredThick":
			tint = s.Hex("#292735")
			opacity += .12
		case "OverlayThin":
			tint = s.Hex(cfg.Accent)
			opacity -= .15
		case "OverlayThick":
			tint = s.Hex(cfg.Accent)
			opacity += .03
		}
		ui.Box().Style(overlay, ui.GradientFill(ui.LinearGradient{From: tint.Alpha(min(1, max(.24, opacity))), To: s.Hex("#171e39").Alpha(min(.98, max(.35, opacity+.14))), Angle: 166}))
		if cfg.Noise > 0 {
			ui.Image(texture).Style(overlay, s.Width(s.Fill), s.Height(s.Fill), s.Opacity(float32(cfg.Noise*2)))
		}
	})
}

func (a *workspace) art(cfg storage.Settings, pic func() *ui.Bitmap) {
	ui.Box().Style(overlay).Draw(func(p *ui.Painter, r ui.Rect) {
		b := pic()
		if b == nil || r.W <= 0 || r.H <= 0 {
			return
		}
		w, h := b.Size()
		scale := max(r.W/float32(w), r.H/float32(h)) * float32(max(1, min(4, cfg.Zoom)))
		sw, sh := r.W/scale, r.H/scale
		x := (float32(w) - sw) * float32(max(0, min(1, .5+cfg.BiasX*.5)))
		y := (float32(h) - sh) * float32(max(0, min(1, .5+cfg.BiasY*.5)))
		p.ImageRegion(b, ui.Rect{X: x, Y: y, W: sw, H: sh}, r)
	})
}
