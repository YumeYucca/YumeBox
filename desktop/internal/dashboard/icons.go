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
	"context"
	"github.com/YumeYucca/YumeBox/desktop/internal/lucide"
	"github.com/YumeYucca/YumeBox/desktop/resources"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/webp"
	"strings"
	"sync"
	"time"
	"unicode"
)

var navMotion = ui.Animation{Duration: 135 * time.Millisecond, Ease: ui.EaseOut}

func glyph(name string) *ui.SVG {
	raw, err := resources.Files.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic("ui: no icon " + name)
	}
	return ui.MustParseSVG(raw)
}

var decodeScene = mustDecodeBitmap
var fetchScene func(context.Context, string) ([]byte, error)
var sceneCacheSize = 4

func loadBitmap(ctx context.Context, name string) (*ui.Bitmap, error) {
	data, err := resources.Scenes.ReadFile(name)
	if err != nil && fetchScene != nil {
		data, err = fetchScene(ctx, name)
	}
	if err != nil {
		return nil, err
	}
	return decodeScene(data), nil
}

func mustDecodeBitmap(data []byte) *ui.Bitmap {
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return bitmap
}

var Symbols = map[string]*ui.SVG{}

func init() {
	for name, icon := range map[string]*ui.SVG{
		"house":            lucide.House(),
		"rocket":           lucide.ArrowUpDown(),
		"link":             lucide.Link(),
		"link-horizontal":  lucide.LinkHorizontal(),
		"package-check":    lucide.PackageCheck(),
		"pencil-ruler":     lucide.PencilRuler(),
		"settings-2":       lucide.Settings2(),
		"settings":         lucide.Settings(),
		"info":             lucide.Info(),
		"play":             lucide.Play(),
		"square":           lucide.Square(),
		"zap":              lucide.Zap(),
		"sparkles":         lucide.Sparkles(),
		"atom":             lucide.Atom(),
		"arrow-down-up":    lucide.ArrowUpDown(),
		"plane-takeoff":    lucide.PlaneTakeoff(),
		"circle-check-big": lucide.CircleCheckBig(),
		"bolt":             lucide.Bolt(),
		"activity":         lucide.Activity(),
		"clock":            lucide.Clock(),
		"circle-gauge":     lucide.CircleGauge(),
		"right":            lucide.ChevronRight(),
		"chevron-down":     lucide.ChevronDown(),
		"downup":           lucide.ChevronsDownUp(),
		"updown":           lucide.ChevronsUpDown(),
		"check":            lucide.Check(),
		"rail":             lucide.PanelLeft(),
		"x":                lucide.X(),
		"folder":           lucide.Folder(),
		"list":             lucide.List(),
		"up":               lucide.ArrowUp(),
		"down":             lucide.ArrowDown(),
		"download":         lucide.Download(),
		"plus":             lucide.Plus(),
		"edit":             lucide.Pencil(),
		"delete":           lucide.Trash2(),
		"search":           lucide.Search(),
		"globe":            lucide.Globe(),
		"shield":           lucide.Shield(),
		"server":           lucide.Server(),
		"server-cog":       lucide.ServerCog(),
		"database":         lucide.Database(),
		"paintbrush":       lucide.Paintbrush(),
		"type":             lucide.Type(),
		"files":            lucide.Files(),
		"clipboard-clock":  lucide.ClipboardClock(),
		"cpu":              lucide.Cpu(),
		"arrow-up-right":   lucide.ArrowUpRight(),
		"ellipsis":         lucide.Ellipsis(),
		"gamepad":          lucide.Gamepad2(),
		"memory":           lucide.MemoryStick(),
		"pause":            lucide.Pause(),
		"power":            lucide.Power(),
		"rotate":           lucide.RotateCw(),
	} {
		Symbols[name] = icon
	}
}

func Symbol(name string, size float32) ui.Element {
	svg, ok := Symbols[name]
	if !ok {
		svg = Symbols["house"]
	}
	return ui.Icon(svg).Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

// flagCache holds parsed circle-flag SVGs by entry name. Only the requested
// country's SVG is decoded; unknown codes fall back to other/earth.svg, as
// in YumeBox.
var flagCache sync.Map

func FlagSVG(countryCode string) *ui.SVG {
	entry := "other/earth.svg"
	code := strings.TrimSpace(countryCode)
	letters := code != ""
	for _, r := range code {
		if !unicode.IsLetter(r) {
			letters = false
			break
		}
	}
	if letters && !strings.EqualFold(code, "xx") {
		entry = strings.ToLower(code) + ".svg"
	}
	if cached, ok := flagCache.Load(entry); ok {
		return cached.(*ui.SVG)
	}
	load := func(name string) *ui.SVG {
		raw, err := resources.Files.ReadFile("nav/flags/" + name)
		if err != nil {
			return nil
		}
		svg, err := ui.ParseSVG(raw)
		if err != nil {
			return nil
		}
		return svg
	}
	var svg *ui.SVG
	if entry != "other/earth.svg" {
		svg = load(entry)
	}
	if svg == nil {
		entry = "other/earth.svg"
		svg = load(entry)
		if svg == nil {
			svg = lucide.Globe()
		}
	}
	flagCache.Store(entry, svg)
	return svg
}
func LatencyGauge(running func() bool, size float32) {
	rotation := ui.NewAnimated(0, navMotion)
	ui.Watch(running, func(active, _ bool) {
		if active {
			rotation.Play([]ui.Keyframe{{Value: 0}, {At: time.Second, Value: 360, Ease: ui.Linear}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		} else if rotation.Peek() > 180 {
			rotation.Set(360)
		} else {
			rotation.Set(0)
		}
	})
	Symbol("circle-gauge", size).Style(ui.LivePose(ui.AnimatedPose{Rotate: rotation}))
}
