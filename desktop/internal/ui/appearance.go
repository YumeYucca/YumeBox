// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"os"

	"github.com/YumeYucca/YumeBox-Desktop/internal/backup"
	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

// Only the sidebar samples the reduced copy. Cropping always uses the original.
type artwork struct {
	full  *ui.Bitmap
	thumb *image.RGBA
}

func decodeArt(data []byte) (*artwork, error) {
	original, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	size := original.Bounds().Size()
	scale := float64(320) / float64(max(size.X, size.Y))
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(size.X)*scale)), max(1, int(float64(size.Y)*scale))))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), original, original.Bounds(), draw.Src, nil)
	return &artwork{ui.NewBitmap(original), dst}, nil
}

func (p *artwork) toned(cfg storage.Appearance) *ui.Bitmap {
	dst := image.NewRGBA(p.thumb.Bounds())
	// Saturate around luma, then adjust contrast around middle gray.
	channel := func(c, grey float64) byte {
		v := grey + (c-grey)*cfg.Saturation
		return byte(min(255, max(0, (v-127.5)*cfg.Contrast+127.5+cfg.Brightness*110)))
	}
	for i := 0; i < len(dst.Pix); i += 4 {
		src := p.thumb.Pix[i : i+4]
		r, g, b := float64(src[0]), float64(src[1]), float64(src[2])
		grey := .2126*r + .7152*g + .0722*b
		dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = channel(r, grey), channel(g, grey), channel(b, grey), src[3]
	}
	return ui.NewBitmap(dst)
}

func grain() *ui.Bitmap {
	dst := image.NewRGBA(image.Rect(0, 0, 512, 768))
	state := uint32(42)
	for i := 0; i < len(dst.Pix); i += 4 {
		state = state*1664525 + 1013904223
		c := byte(state >> 24)
		dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = c, c, c, 255
	}
	return ui.NewBitmap(dst)
}

var texture = grain()

func loadArt(path string) (*artwork, []byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("请选择普通图片文件")
	}
	var b backup.Bundle
	if err := b.LoadWallpaper(path); err != nil {
		return nil, nil, err
	}
	pic, err := decodeArt(b.Wallpaper)
	return pic, b.Wallpaper, err
}

type appearanceDraft struct {
	theme, language, source, blend, quote, author                      *ui.Signal[string]
	accent                                                             *ui.Signal[s.Color]
	flat, still, classic, noLens                                       *ui.Signal[bool]
	zoom, x, y, blur, noise, brightness, contrast, saturation, clarity *ui.Signal[float64]
	art                                                                *ui.Signal[*artwork]
	path                                                               string
	data                                                               []byte
}

func (a *workspace) appearanceDraft(current storage.Settings) *appearanceDraft {
	if current.Language == "" {
		current.Language = "System"
	}
	return &appearanceDraft{
		theme: ui.NewSignal(current.Theme), language: ui.NewSignal(current.Language), source: ui.NewSignal(current.Source), blend: ui.NewSignal(current.Blend), quote: ui.NewSignal(current.Quote), author: ui.NewSignal(current.Author), accent: ui.NewSignal(s.Hex(current.Accent)),
		flat: ui.NewSignal(current.Flat), still: ui.NewSignal(current.Still), classic: ui.NewSignal(current.Classic), noLens: ui.NewSignal(current.NoLens),
		zoom: ui.NewSignal(current.Zoom), x: ui.NewSignal(current.BiasX), y: ui.NewSignal(current.BiasY), blur: ui.NewSignal(current.Blur), noise: ui.NewSignal(current.Noise), brightness: ui.NewSignal(current.Brightness), contrast: ui.NewSignal(current.Contrast), saturation: ui.NewSignal(current.Saturation), clarity: ui.NewSignal(current.Clarity),
		art: ui.NewSignal(a.picture.Peek()), path: current.Wallpaper,
	}
}

func (d *appearanceDraft) apply(cfg storage.Settings) storage.Settings {
	cfg.Appearance = storage.Appearance{Language: d.language.Get(), Source: d.source.Get(), Blend: d.blend.Get(), Classic: d.classic.Get(), Still: d.still.Get(), NoLens: d.noLens.Get(), Zoom: d.zoom.Get(), BiasX: d.x.Get(), BiasY: d.y.Get(), Blur: d.blur.Get(), Noise: d.noise.Get(), Brightness: d.brightness.Get(), Contrast: d.contrast.Get(), Saturation: d.saturation.Get(), Clarity: d.clarity.Get()}
	c := d.accent.Get()
	cfg.Accent = fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	cfg.Theme, cfg.Quote, cfg.Author, cfg.Flat, cfg.Wallpaper = d.theme.Get(), d.quote.Get(), d.author.Get(), d.flat.Get(), d.path
	return cfg
}

func (d *appearanceDraft) choose(source string, pic *artwork, data []byte) {
	d.path, d.data = "", data
	d.source.Set(source)
	d.art.Set(pic)
	d.zoom.Set(1)
	d.x.Set(0)
	d.y.Set(0)
	if source == "moe" {
		d.y.Set(-.58)
	}
}

func (a *workspace) appearance(d *appearanceDraft) {
	chooseFile := func(path string) {
		a.run("读取壁纸", func(ctx context.Context) (completion, error) {
			source := "file"
			if path == "" {
				found, err := platform.Wallpaper(ctx)
				if err != nil {
					return nil, err
				}
				source, path = "system", found
			}
			pic, data, err := loadArt(path)
			if err != nil {
				return nil, err
			}
			return func() { d.choose(source, pic, data) }, nil
		})
	}
	slider := func(key string, v *ui.Signal[float64], lo, hi, step float64) {
		ui.Row().Style(row, s.Height(26)).Children(func() {
			ui.Text(a.tr(key)).Style(s.Width(92), s.SingleLine(true))
			ui.StepSlider(v, lo, hi, step).Label(a.tr(key)).Style(stretch)
			ui.Text(func() string { return fmt.Sprintf("%.4g", v.Get()) }).Style(muted, s.Width(46))
		})
	}
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			symbol("sparkles", 16)
			ui.SelectNamed(d.theme, []string{"跟随系统", "浅色", "深色"}, a.tr).Style(stretch)
			ui.Text(a.tr("语言")).Style(muted)
			ui.SelectNamed(d.language, []string{"System", "Zh", "ZhHant", "En", "Ja", "Ru"}, func(v string) string {
				return map[string]string{"System": a.tr("跟随系统"), "Zh": "简体中文", "ZhHant": "繁體中文", "En": "English", "Ja": "日本語", "Ru": "Русский"}[v]
			}).Label(a.tr("语言")).Style(stretch)
		})
		ui.Row().Style(row).Children(func() {
			ui.Text(a.tr("强调色")).Style(muted)
			for _, color := range []string{"#007339", "#4378BC", "#7855B7", "#BE5378"} {
				ui.Button("").Label(color).Style(touch, s.Width(26), s.Height(26), s.Padding(0), s.BorderWidth(0), s.Radius(13), s.Background(s.Hex(color))).OnClick(func() { d.accent.Set(s.Hex(color)) })
			}
			ui.ColorWell(d.accent).Label(a.tr("强调色"))
		})
		preview := func() {
			ui.DynamicOn(func() storage.Settings { return d.apply(storage.Defaults()) }, func(cfg storage.Settings) {
				size := a.window.Size().Get()
				// Keep this preview proportional to the visible desktop surface.
				w, h := float32(size.Width), float32(size.Height)
				rail := float32(198)
				if w < 800 {
					rail = 0
					h -= 66
				} else if w < 1100 || a.collapsed.Peek() {
					rail = 76
				}
				scale := min(228/max(1, h), .47)
				if w >= 1020 {
					scale = min(scale, 410/w)
				} else {
					scale = min(scale, 470/w)
				}
				ui.Row().Style(s.Width(w*scale), s.Height(h*scale), s.NoShrink(true), s.Align(s.Stretch), s.Overflow(s.Clip), s.Radius(18), s.Background(sheet), softShadow).Children(func() {
					if rail > 0 {
						ui.Box().Style(s.Width(rail*scale), s.Overflow(s.Clip), s.Align(s.Center), s.Padding(12, 0)).Children(func() {
							a.glassLayer(cfg, d.art.Get())
							ui.Image(icon).Style(s.Width(18), s.Height(18))
							if rail > 100 {
								ui.Text(func() string { return a.clock.Get().Format("15:04") }).Style(s.FontWeight(s.Bold), s.FontSize(14), s.TextColor(white), s.Margin(8, 0))
							}
						})
					}
					ui.Box().Style(stretch, s.Overflow(s.Clip)).Children(func() {
						a.art(cfg, func() *ui.Bitmap { return d.art.Get().full })
						ui.Box().Style(overlay, ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{At: .45, Color: s.Transparent}, {At: 1, Color: s.Hex("#121c37aa")}}}))
						ui.Text(greeting(a.clock.Peek())).Style(s.Position(s.Absolute), s.Bottom(46), s.Left(13), s.FontSize(19), s.FontWeight(s.Bold), s.TextColor(white))
						ui.Row().Style(s.Position(s.Absolute), s.Bottom(10), s.Left(10), s.Right(10), s.Radius(9), s.Height(27), s.Background(sheet.Alpha(.87)), s.Padding(0, 8), s.Align(s.Center)).Children(func() {
							symbol("settings-2", 13)
							ui.Spacer()
							ui.Box().Style(s.Width(55), s.Height(16), s.Radius(8), s.Background(s.Hex(cfg.Accent)))
						})
					})
				})
			})
		}
		controls := func() {
			ui.Row().Style(row).Children(func() {
				for _, choice := range []struct {
					id, key string
					fn      func()
				}{
					{"sky", "晴空", func() { d.choose("sky", sky, nil) }}, {"moe", "原版", func() { d.choose("moe", wallpaper, nil) }}, {"system", "系统壁纸", func() { chooseFile("") }}, {"file", "选择图片", func() { a.pick(a.tr("选择图片"), chooseFile) }},
				} {
					action(a.tr(choice.key), choice.fn).Style(s.Dynamic(func() s.Attr {
						if d.source.Get() == choice.id {
							return s.Of(s.Background(accent.Alpha(.15)), s.TextColor(accent))
						}
						return s.Background(wash)
					})).Disabled(a.busy)
				}
				ui.Spacer()
				action(a.tr("重置"), func() { d.zoom.Set(1); d.x.Set(0); d.y.Set(0) })
			})
			slider("缩放", d.zoom, 1, 4, .01)
			slider("水平偏移", d.x, -1, 1, .01)
			slider("垂直偏移", d.y, -1, 1, .01)
		}
		ui.DynamicOn(func() [2]float32 {
			size := a.window.Size().Get()
			return [2]float32{float32(size.Width), float32(size.Height)}
		}, func(_ [2]float32) {
			if a.window.Size().Peek().Width >= 1070 && (a.language() == "Zh" || a.language() == "ZhHant") {
				ui.Row().Style(row, s.Gap(22)).Children(func() { preview(); ui.Column().Style(stretch, s.Gap(17)).Children(controls) })
			} else {
				ui.Column().Style(s.Align(s.Center)).Children(preview)
				controls()
			}
		})
	})
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("Liquid Glass").Style(sectionTitle, stretch)
			ui.Switch(d.classic, a.tr("经典首页"))
			ui.Switch(d.still, a.tr("减少动效"))
		})
		ui.Row().Style(row).Children(func() {
			ui.Switch(d.flat, a.tr("降低透明度"))
			ui.Switch(d.noLens, a.tr("关闭透镜"))
			ui.Select(d.blend, storage.Blends).Label(a.tr("混合模式")).Style(stretch)
		})
		slider("清晰度", d.clarity, 0, 1, .01)
		slider("模糊半径", d.blur, 0, 100, 1)
		slider("噪点", d.noise, 0, .1, .0005)
		slider("亮度", d.brightness, -1, 1, .01)
		slider("对比度", d.contrast, 0, 3, .01)
		slider("饱和度", d.saturation, 0, 3, .01)
		action(a.tr("重置"), func() {
			defaults := storage.MoeDefaults()
			d.clarity.Set(defaults.Clarity)
			d.blur.Set(defaults.Blur)
			d.noise.Set(defaults.Noise)
			d.brightness.Set(defaults.Brightness)
			d.contrast.Set(defaults.Contrast)
			d.saturation.Set(defaults.Saturation)
			d.blend.Set(defaults.Blend)
		})
		ui.TextInput(d.quote).Placeholder(a.tr("首页文案"))
		ui.TextInput(d.author).Placeholder(a.tr("作者"))
	})
}
