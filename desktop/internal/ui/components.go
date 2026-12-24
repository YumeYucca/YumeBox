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
	"github.com/YumeYucca/YumeBox/desktop/internal/lucide"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var symbols = map[string]*ui.SVG{}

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
		symbols[name] = icon
	}
}

func symbol(name string, size float32) ui.Element {
	svg, ok := symbols[name]
	if !ok {
		svg = symbols["house"]
	}
	return ui.Icon(svg).Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

func pageSymbol(name string, size float32) ui.Element {
	return symbol(name, size)
}

func headerTitle(pal *palette, title, detail string) ui.Element {
	return ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text(title).Style(s.FontSize(fontPx(15)), s.FontWeight(650), s.TextColor(pal.text))
		if detail != "" {
			ui.Text(detail).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
		}
	})
}

func sectionCard(pal *palette, el ui.Element) ui.Element {
	return el.Style(s.Radius(compactCardRadius), s.Padding(14, 16), s.Gap(10)).Material(pal.contentCard())
}

// actionBtn is the secondary button used by pages.
func actionBtn(key, label string, pal *palette) ui.Element {
	return buttonElement(key, label, "", false, 30, 8, false, pal)
}

// primaryBtn is the accent button used by pages.
func primaryBtn(key, label string, pal *palette) ui.Element {
	return buttonElement(key, label, "", true, 30, 8, false, pal)
}

// roundAction is a quiet square button with an icon, as in a toolbar.
func roundAction(pal *palette, key, name, label string) ui.Element {
	return roundButton(pal, key, label).Children(func() { symbol(name, 16) })
}

func roundButton(pal *palette, key, label string) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(30), s.Height(28), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(pal.textMuted),
		s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)),
		s.Pressed(s.Background(pal.rowPressed)),
		s.Disabled(s.TextColor(pal.textFaint)),
	)
}
