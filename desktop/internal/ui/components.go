// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"github.com/YumeYucca/YumeBox-Desktop/resources"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sections = []struct{ label, icon string }{{"首页", "house"}, {"代理", "rocket"}, {"配置", "scroll-text"}, {"连接", "link"}, {"流量统计", "chart-column"}, {"扩展资源", "package-check"}, {"设置", "settings-2"}}
var symbols = map[string]*ui.SVG{}

func init() {
	for _, name := range []string{"house", "rocket", "scroll-text", "link", "chart-column", "package-check", "settings-2", "play", "square", "redo-dot", "zap", "sparkles", "atom", "arrow-down-up", "plane-takeoff", "circle-check-big", "bolt", "wifi-cog", "zashboard"} {
		raw, err := resources.Files.ReadFile("nav/" + name + ".svg")
		if err != nil {
			panic(err)
		}
		symbols[name] = ui.MustParseSVG(raw)
	}
}

var (
	card         = s.Of(s.Padding(20), s.Gap(12), s.Radius(20), s.Background(sheet.Alpha(.95)), s.BorderWidth(1), s.BorderColor(edge), softShadow)
	sectionTitle = s.Of(s.FontSize(17), s.FontWeight(s.Bold))
	row          = s.Of(s.Gap(10), s.Align(s.Center))
	stretch      = s.Of(s.Grow(1), s.MinWidth(0))
	surface      = s.LightDark(s.Hex("#eff3f6"), s.Hex("#141923"))
)

func glyph(name string) { ui.Icon(symbols[name]).Style(s.Width(19), s.Height(19)) }
func action(label string, fn func()) ui.Element {
	return ui.Button(label).Style(s.Height(36), s.Radius(12), s.BorderWidth(0), s.Background(wash), s.Hover(s.Background(s.Palette.Accent.Alpha(.15))), touch).OnClick(fn)
}

func primary(label string, fn func()) ui.Element {
	return ui.PrimaryButton(label).Style(s.Height(40), s.Radius(13), touch).OnClick(fn)
}

func line(label, value string) {
	ui.Row().Style(row).Children(func() { ui.Text(label).Style(muted); ui.Text(value).Style(stretch, s.SingleLine(true)) })
}

func (a *workspace) theme(cfg storage.Settings) {
	if cfg.Still {
		a.window.SetMotion(ui.MotionReduced)
	} else {
		a.window.SetMotion(ui.MotionSystem)
	}
	light, dark := *ui.LightTheme(), *ui.DarkTheme()
	color := s.Hex(cfg.Accent)
	for _, t := range []*ui.Theme{&light, &dark} {
		if t == &dark {
			color = color.Mix(s.Hex("#f5ffff"), .46)
		}
		t.Accent = color
		t.AccentHover = color.Mix(s.Hex("#000000"), .1)
		t.AccentPressed = color.Mix(s.Hex("#000000"), .22)
		t.AccentText = s.Hex("#ffffff")
		if int(color.R)*299+int(color.G)*587+int(color.B)*114 > 153000 {
			t.AccentText = s.Hex("#132630")
		}
	}
	switch cfg.Theme {
	case "深色":
		a.window.SetTheme(&dark)
	case "浅色":
		a.window.SetTheme(&light)
	default:
		a.window.SetThemes(&light, &dark)
	}
}

func roundAction(name, label string, fn func()) ui.Element {
	return ui.Button("").Tooltip(label).Label(label).Style(s.Width(46), s.Height(46), s.Padding(0), s.Radius(23), s.BorderWidth(1), s.BorderColor(wash), s.Background(sheet), softShadow, s.Hover(s.Background(wash)), touch).OnClick(fn).Children(func() { symbol(name, 20) })
}

func init() {
	for k, path := range map[string]string{"right": "m9 6 6 6-6 6", "rail": "M4 4h16v16H4zM10 4v16", "activity": "M2 12h5l3-9 4 18 3-9h5", "clock": "M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l3 2", "x": "M6 6l12 12M6 18L18 6", "folder": "M3 5h6l2 2h10v12H3z", "globe": "M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M3 12h18M12 3q-8 9 0 18 8-9 0-18", "list": "m7 10 5 5 5-5", "up": "M12 21V3m-7 7 7-7 7 7", "down": "M12 3v18m-7-7 7 7 7-7", "plus": "M12 5v14M5 12h14", "edit": "m15 5 4 4M4 20l5-1 12-12-4-4L5 15z", "delete": "M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7", "copy": "M8 8h13v13H8zM16 5V3H3v13h2", "search": "M15 15l6 6M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0"} {
		symbols[k] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
	}
}
