// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox/resources"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sections = []struct{ label, icon string }{
	{"首页", "house"}, {"代理", "rocket"}, {"配置", "scroll-text"}, {"连接", "link"},
	{"流量统计", "chart-column"}, {"扩展资源", "package-check"},
}

var symbols = map[string]*ui.SVG{}

func init() {
	for _, name := range []string{"house", "rocket", "scroll-text", "link", "chart-column", "package-check", "settings-2", "play", "square", "redo-dot", "zap", "sparkles", "atom", "arrow-down-up", "plane-takeoff", "circle-check-big", "bolt"} {
		raw, err := resources.Files.ReadFile("nav/" + name + ".svg")
		if err != nil {
			panic(err)
		}
		symbols[name] = ui.MustParseSVG(raw)
	}
	for name, icon := range map[string]string{
		"updown": "chevrons-up-down", "check": "check", "right": "chevron-right",
		"rail": "panel-left", "activity": "activity", "clock": "clock", "x": "x",
		"folder": "folder", "list": "list", "up": "arrow-up", "down": "arrow-down",
		"plus": "plus", "edit": "pencil", "delete": "trash-2", "copy": "copy",
		"search": "search", "globe": "globe",
	} {
		symbols[name] = glyph("lucide-" + icon)
	}
}

func symbol(name string, size float32) ui.Element {
	return ui.Icon(symbols[name]).Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

func pageSymbol(name string, size float32) ui.Element {
	return ui.Icon(symbols[name]).Style(s.Width(size), s.Height(size), s.NoShrink(true))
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
	return el.Style(s.Background(pal.chip), s.Radius(12), s.Padding(14, 16), s.Gap(10))
}

// actionBtn is the secondary button used by pages, as Kero's button.
func actionBtn(key, label string, pal *palette) ui.Element {
	return buttonElement(key, label, "", false, 30, 8, false, pal)
}

// primaryBtn is the accent button used by pages, as Kero's.
func primaryBtn(key, label string, pal *palette) ui.Element {
	return buttonElement(key, label, "", true, 30, 8, false, pal)
}

// roundAction is a quiet square button with an icon, as in a toolbar.
func roundAction(pal *palette, key, name, label string) ui.Element {
	b := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(30), s.Height(28), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(pal.textMuted),
		s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)),
		s.Pressed(s.Background(pal.rowHover.Alpha(0.12))),
	)
	b.Children(func() { symbol(name, 16) })
	return b
}
