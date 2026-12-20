// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox/resources"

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
	for k, path := range map[string]string{
		"updown": "m7 15 5 5 5-5M7 9l5-5 5 5", "check": "m5 12 5 5 9-10",
		"right": "m9 6 6 6-6 6", "rail": "M4 4h16v16H4zM10 4v16",
		"activity": "M2 12h5l3-9 4 18 3-9h5", "clock": "M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l3 2",
		"x": "M6 6l12 12M6 18L18 6", "folder": "M3 5h6l2 2h10v12H3z",
		"list": "m7 10 5 5 5-5", "up": "M12 21V3m-7 7 7-7 7 7", "down": "M12 3v18m-7-7 7 7 7-7",
		"plus": "M12 5v14M5 12h14", "edit": "m15 5 4 4M4 20l5-1 12-12-4-4L5 15z",
		"delete": "M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7",
		"copy":   "M8 8h13v13H8zM16 5V3H3v13h2", "search": "M15 15l6 6M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0",
		"globe": "M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18",
	} {
		symbols[k] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
	}
}

func symbol(c *ui.Context, name string, size float32) ui.Element {
	return ui.Icon(c, symbols[name]).Size(size, size).Shrink(0)
}

func pageSymbol(c *ui.Context, name string, size float32) ui.Element {
	return ui.Icon(c, symbols[name]).Size(size, size).Shrink(0)
}

func headerTitle(c *ui.Context, pal *palette, title, detail string) ui.Element {
	return ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, title).FontSize(15).FontWeight(650).TextColor(pal.text)
		if detail != "" {
			ui.Text(c, detail).FontSize(12).TextColor(pal.textMuted)
		}
	})
}

func sectionCard(c *ui.Context, pal *palette, el ui.Element) ui.Element {
	return el.Background(pal.chip).Radius(12).Padding(14, 16).Gap(10)
}

func stretch(c *ui.Context) *ui.Context { return c }

// actionBtn is the secondary button used by pages, as Kero's button.
func actionBtn(c *ui.Context, key, label string, pal *palette) ui.Element {
	return buttonElement(c, key, label, "", false, 30, 8, false, pal)
}

// primaryBtn is the accent button used by pages, as Kero's.
func primaryBtn(c *ui.Context, key, label string, pal *palette) ui.Element {
	return buttonElement(c, key, label, "", true, 30, 8, false, pal)
}

// roundAction is a quiet square button with an icon, as in a toolbar.
func roundAction(c *ui.Context, pal *palette, key, name, label string) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(30, 28).Radius(7).Center().TextColor(pal.textMuted).Label(label).Tooltip(label)
	if b.Pressed() {
		b.Background(pal.rowHover.Alpha(0.12))
	} else if b.Hovered() {
		b.Background(pal.rowHover)
		b.TextColor(pal.text)
	}
	b.Children(func() { symbol(c, name, 16) })
	return b
}
