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
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

type Tabs struct {
	Tr      func(string) string
	Sliders map[string]*Motion
}

const miniTabW = 29

func MiniTabsWidth(count int) float32 { return 4 + miniTabW*float32(count) }

type Item struct{ Title, Icon string }
type TabLayout int

const (
	TabFull TabLayout = iota
	TabEqual
	TabTight
	TabMini
)

// Positions are fractions of the track so resizing the window during a
// slide doesn't leave the thumb pointing at an old screen coordinate.
type tabSpan struct{ x, width float32 }
type Motion struct {
	selected    int
	from, shown tabSpan
	start       time.Time
}

func TabFont() s.Attr {
	return s.Of(s.FontSize(fontPx(12.5)), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"))
}

func TabContent(pal *Palette, button ui.Element, label, icon string, layout TabLayout) ui.Element {
	return button.Label(label).Style(
		s.TextColor(pal.TrackMuted), s.Hover(s.TextColor(pal.ToolIcon)),
		s.Pressed(s.TextColor(pal.TabText)), s.Checked(s.TextColor(pal.TabText)),
		s.Disabled(s.TextColor(pal.TextFaint)),
	).Children(func() {
		if layout == TabMini {
			Symbol(icon, 15)
			return
		}
		if layout == TabEqual && icon != "" {
			Symbol(icon, 14)
		}
		ui.Text(label).Style(TabFont(), s.MinWidth(0)).TooltipTruncated()
	})
}

func (a *Tabs) SlidingThumb(key string, pal *Palette, bar ui.Element, buttons []ui.Element, selected func() int, radius float32) {
	if a.Sliders == nil {
		a.Sliders = make(map[string]*Motion)
	}
	m := a.Sliders[key]
	if m == nil {
		m = &Motion{}
		a.Sliders[key] = m
	}
	ui.Effect(func() { _ = selected(); bar.Repaint() })
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		i := selected()
		if i < 0 || i >= len(buttons) || r.W <= 0 {
			*m = Motion{selected: -1}
			return
		}
		b := buttons[i].LayoutBounds()
		parent := bar.LayoutBounds()
		target := tabSpan{(b.X - parent.X) / r.W, b.W / r.W}
		if m.selected != i {
			m.selected, m.from, m.start = i, m.shown, p.Now()
		}
		m.shown = target
		t := float32(p.Now().Sub(m.start)) / float32(220*time.Millisecond)
		if m.from.width > 0 && t >= 0 && t < 1 && !p.ReduceMotion() {
			t = ui.EaseOut(t)
			m.shown.x = m.from.x + (target.x-m.from.x)*t
			m.shown.width = m.from.width + (target.width-m.from.width)*t
			p.AnimationFrame()
		}
		box := ui.Rect{X: r.X + m.shown.x*r.W, Y: r.Y + b.Y - parent.Y, W: m.shown.width * r.W, H: b.H}
		p.Shadow(box, radius, 0, 1, 2, 0, pal.CardShadow)
		p.Fill(box, pal.TabFill, radius)
	})
}

func (a *Tabs) Bar(pal *Palette, key string, items []Item, active *ui.Signal[int], layout TabLayout) ui.Element {
	padding := float32(12)
	if layout == TabTight {
		padding = 6
	}
	if layout == TabMini {
		padding = 4
	}
	tabs := ui.TabsBase(active)
	bar := tabs.List.Key("tabs").Label(a.Tr(key)).Style(s.NoShrink(true), s.Height(toolbarH), s.Padding(2), s.Radius(toolbarH/2), s.Background(pal.Track), s.Align(s.Center))
	if layout == TabEqual {
		bar.Style(s.Width(s.Fill))
	}
	buttons := make([]ui.Element, len(items))
	bar.Children(func() {
		for index, item := range items {
			label := a.Tr(item.Title)
			btn := tabs.Tab().Key("tab-"+item.Title).Style(
				s.Height(28), s.Radius(14), s.Padding(0, padding), s.Gap(7), s.Align(s.Center), s.Justify(s.Center),
			)
			if layout == TabMini {
				btn.Tooltip(label).Style(s.MinWidth(miniTabW))
			}
			if layout == TabEqual {
				btn.Tooltip(label).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(0, 6))
			}
			buttons[index] = TabContent(pal, btn, label, item.Icon, layout)
		}
	})
	a.SlidingThumb(key, pal, bar, buttons, active.Get, 14)
	return bar
}

var RoutingModes = [...]struct{ ID, Key, Icon string }{
	{"rule", "规则", "list"}, {"global", "全局", "globe"}, {"direct", "直连", "arrow-up-right"},
}

type TabWidths struct{ Full, Tight float32 }

func (a *Tabs) Measure(items []Item) TabWidths {
	text := float32(4)
	font := TabFont()
	for _, item := range items {
		text += ui.Current().ShapeText(a.Tr(item.Title), font, 0).Width + 2
	}
	n := float32(len(items))
	return TabWidths{Full: text + 24*n, Tight: text + 12*n}
}

func (w TabWidths) Fit(available float32) TabLayout {
	switch {
	case available >= w.Full:
		return TabFull
	case available >= w.Tight:
		return TabTight
	default:
		return TabMini
	}
}

// Keep a visible separation even when the action label needs extra space.
const MinModeGap = 4

// Give the actions their natural width on the first frame. The mode picker
// adapts to the remaining space, never moving the power button offscreen.
func (a *Tabs) HomeToolbar(pal *Palette, snapshot func() *proxy.Snapshot, busy func() bool, setMode func(string), actions func()) {
	ui.Row().Key("home-controls").Style(s.Width(s.Fill), s.Height(toolbarH), s.Align(s.Center)).Children(func() {
		slot := ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(toolbarH), s.Align(s.Center), s.Overflow(s.Clip))
		size := slot.Size()
		minimum := MiniTabsWidth(len(RoutingModes))
		gap := func() float32 { return min(ToolbarGap, max(MinModeGap, size.Get().Width-minimum)) }
		available := func() float32 { return size.Get().Width - gap() }
		slot.Children(func() {
			ui.Spacer()
			ui.Show(func() bool { return available() >= minimum }, func() {
				a.Modes(pal, available, snapshot, busy, setMode)
			})
			ui.Box().Style(s.Width(gap), s.NoShrink(true))
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(ToolbarGap), s.Align(s.Center)).Children(actions)
	})
}

func (a *Tabs) Modes(pal *Palette, available func() float32, snapshot func() *proxy.Snapshot, busy func() bool, setMode func(string)) {
	var items [len(RoutingModes)]Item
	for i, mode := range RoutingModes {
		items[i] = Item{Title: mode.Key, Icon: mode.Icon}
	}
	widths := a.Measure(items[:])
	layout := ui.NewMemo(func() TabLayout { return widths.Fit(available()) })
	confirmed := func() int {
		if snap := snapshot(); snap != nil {
			for i, mode := range RoutingModes {
				if strings.EqualFold(mode.ID, snap.Mode) {
					return i
				}
			}
		}
		return -1
	}
	selected := ui.NewSignal(-1)
	ui.Watch(confirmed, func(i, _ int) { selected.Set(i) })
	ui.Dynamic(func() {
		bar := a.Bar(pal, "运行模式", items[:], selected, layout.Get())
		bar.Disabled(func() bool { return snapshot() == nil || busy() })
		bar.Tooltip(func() string {
			if snapshot() == nil {
				return a.Tr("请先启动内核、预览节点或连接远程控制器")
			}
			return ""
		})
		// TabsBase writes the user's choice before OnChange. Keep the thumb
		// on the confirmed mode until the controller publishes its response.
		bar.OnChange(func() {
			requested := selected.Peek()
			selected.Set(confirmed())
			setMode(RoutingModes[requested].ID)
		})
	})
}
