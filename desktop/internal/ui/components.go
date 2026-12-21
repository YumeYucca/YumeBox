// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var symbols = map[string]*ui.SVG{
	"house":            lucide.House(),
	"rocket":           lucide.Rocket(),
	"scroll-text":      lucide.ScrollText(),
	"link":             lucide.Link(),
	"chart-column":     lucide.ChartColumn(),
	"package-check":    lucide.PackageCheck(),
	"nav-collapse":     lucide.PanelLeftClose(),
	"settings-2":       lucide.Settings2(),
	"play":             lucide.Play(),
	"pause":            lucide.Pause(),
	"power":            lucide.Power(),
	"gamepad":          lucide.Gamepad2(),
	"shield":           lucide.Shield(),
	"square":           lucide.Square(),
	"redo-dot":         lucide.RotateCw(),
	"zap":              lucide.Zap(),
	"sparkles":         lucide.Sparkles(),
	"atom":             lucide.Atom(),
	"arrow-down-up":    lucide.ArrowUpDown(),
	"plane-takeoff":    lucide.PlaneTakeoff(),
	"circle-check-big": lucide.CircleCheckBig(),
	"bolt":             lucide.Bolt(),
	"updown":           lucide.ChevronsUpDown(),
	"check":            lucide.Check(),
	"right":            lucide.ChevronRight(),
	"rail":             lucide.PanelLeft(),
	"activity":         lucide.Activity(),
	"clock":            lucide.Clock(),
	"x":                lucide.X(),
	"folder":           lucide.Folder(),
	"list":             lucide.List(),
	"up":               lucide.ArrowUp(),
	"down":             lucide.ArrowDown(),
	"plus":             lucide.Plus(),
	"more":             lucide.Ellipsis(),
	"edit":             lucide.Pencil(),
	"delete":           lucide.Trash2(),
	"copy":             lucide.Copy(),
	"search":           lucide.Search(),
	"globe":            lucide.Globe(),
	"chevron-down":     lucide.ChevronDown(),
	"chevron-right":    lucide.ChevronRight(),
	"arrow-up-right":   lucide.ArrowUpRight(),
	"chevrons-up-down": lucide.ChevronsUpDown(),
	"qr-code":          lucide.QrCode(),
	"arrow-up-down":    lucide.ArrowUpDown(),
	"database":         lucide.Database(),
	"cpu":              lucide.Cpu(),
	"files":            lucide.Files(),
	"info":             lucide.Info(),
	"paintbrush":       lucide.Paintbrush(),
	"type":             lucide.Type(),
	"server-cog":       lucide.ServerCog(),
	"package":          lucide.Package(),
	"clipboard-clock":  lucide.ClipboardClock(),
}

func scrollArea(key string, state *ui.ScrollState, content func()) ui.Element {
	appCtx.Key(key)
	return layout.ScrollArea(appCtx, layout.ScrollAreaProps{State: state}, content)
}

func symbol(name string, size float32) ui.Element {
	svg := symbols[name]
	if svg == nil {
		svg = symbols["house"]
	}
	return ui.Icon(appCtx, svg).FontSize(size).Shrink(0)
}

// actionBtn is the outlined secondary button used by pages.
func actionBtn(key, label string, pal *palette) ui.Element {
	appCtx.Key(key)
	b := action.Button(appCtx, label, action.ButtonProps{Variant: action.Default, Size: theme.Middle})
	b.Label(label)
	return b
}

// primaryBtn is the filled primary button used by pages.
func primaryBtn(key, label string, pal *palette) ui.Element {
	appCtx.Key(key)
	b := action.Button(appCtx, label, action.ButtonProps{Variant: action.Primary, Size: theme.Middle})
	b.Label(label)
	return b
}

// roundAction is a quiet square button with an icon, as in a toolbar.
func roundAction(pal *palette, key, name, label string) ui.Element {
	appCtx.Key(key)
	return action.ActionIcon(appCtx, symbols[name], action.ActionIconProps{
		Size: theme.Small, BlockSize: 28, GlyphSize: 16, Title: label,
	}).Label(label)
}
