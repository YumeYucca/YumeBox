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
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"regexp"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	HomeMotion  = ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseInOut}
	HomeContent = ui.ContentTransition{Animation: HomeMotion}
	homeFade    = s.Of(s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{Opacity: true, Animation: HomeMotion}))
)

type Route struct {
	Group, Node, Mode string
}

func CurrentRoute(snap *proxy.Snapshot, group string) Route {
	if snap == nil {
		return Route{}
	}
	route := Route{Group: group, Mode: strings.ToLower(snap.Mode)}
	if route.Mode == "direct" {
		route.Node = "DIRECT"
		return route
	}
	if route.Mode == "global" && snap.Proxies["GLOBAL"].All != nil {
		route.Group = "GLOBAL"
	}
	route.Node = snap.ExitNode(route.Group)
	if snap.Proxies[route.Node].All != nil {
		// A cycle or a group without a selection is not an exit node.
		route.Node = ""
	}
	return route
}

var newYorkNode = regexp.MustCompile(`(?i)纽约|紐約|ニューヨーク|(^|[^a-z])(new[ _-]*york|nyc?)([^a-z]|$)`)

func homeRegion(node string) string {
	code := ExtractName(node).Code
	if code == "US" || newYorkNode.MatchString(node) {
		return "us-ny"
	}
	switch code {
	case "JP", "HK", "SG", "TW", "KR", "GB", "DE":
		return strings.ToLower(code)
	case "UK":
		return "gb"
	default:
		return "default"
	}
}

func CanProbeNode(node string) bool {
	return node != "" && !strings.EqualFold(node, "REJECT")
}

type heroScene struct {
	bitmap  *ui.Bitmap
	opacity float32
}

type heroState struct {
	route *ui.Memo[Route]
	scene *ui.Async[heroScene]
}

// Keep the scene alive across page changes so selecting a proxy starts
// decoding its artwork before the user returns home.
func (a *Home) newHeroState(pal *Palette) heroState {
	route := ui.NewMemo(a.Route)
	dir := "regions/"
	directOpacity, stoppedOpacity := float32(.28), float32(.55)
	if pal.Dark {
		dir += "night/"
		// Night scenes lose their midtones sooner against the dark pane.
		directOpacity, stoppedOpacity = .68, .80
	}
	type request struct {
		region  string
		opacity float32
	}
	type picture struct {
		region string
		bitmap *ui.Bitmap
	}
	// Only fetch workers take this lock. Bound decoded WebPs and their
	// mipmaps, and let a rapid return reuse a decode already in progress.
	var mu sync.Mutex
	recent := make([]picture, sceneCacheSize)
	scene := ui.NewAsync(func() request {
		r := route.Get()
		q := request{homeRegion(r.Node), 1}
		if r.Mode == "direct" {
			q.opacity = directOpacity
		} else if !a.Online() {
			q.opacity = stoppedOpacity
		}
		return q
	}, func(ctx context.Context, q request) (heroScene, error) {
		mu.Lock()
		defer mu.Unlock()
		if err := ctx.Err(); err != nil {
			return heroScene{}, err
		}
		i := 0
		for i < len(recent) && recent[i].region != q.region {
			i++
		}
		if i == len(recent) {
			i--
			bitmap, err := loadBitmap(ctx, dir+q.region+".webp")
			if err != nil {
				if ctx.Err() != nil {
					return heroScene{}, ctx.Err()
				}
				// A missing asset must not poison the regional cache.
				for _, p := range recent {
					if p.region == "default" {
						return heroScene{p.bitmap, q.opacity}, nil
					}
				}
				bitmap, err = loadBitmap(ctx, dir+"default.webp")
				if err != nil {
					return heroScene{}, err
				}
				q.region = "default"
			}
			recent[i] = picture{q.region, bitmap}
		}
		pic := recent[i]
		copy(recent[1:], recent[:i])
		recent[0] = pic
		return heroScene{pic.bitmap, q.opacity}, nil
	})
	return heroState{route, scene}
}

func (a *Home) homeHero(pal *Palette, width func() float32, compact ui.Reader[bool], hero heroState) {
	ui.Row().Key("home-hero").Style(s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.Dynamic(func() s.Attr {
			if compact.Get() {
				return s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.Gap(4), s.Padding(18, 0, 10, 0))
			}
			h := ui.Current().Size().Get().Height
			return s.Of(s.MinHeight(min(410, max(190, h*.375))), s.Padding(16, 0, 22, 0))
		}),
	).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Align(s.Start), s.Width(func() float32 {
			if compact.Get() {
				return width()
			}
			return max(width()*.42, fontPx(300))
		})).Children(func() {
			a.heroRoute(pal, hero.route, width)
		})
		sceneWidth := func() float32 {
			if compact.Get() {
				return min(width(), 440)
			}
			return min(width()*.58, width()-fontPx(300))
		}
		ui.Box().Style(s.Width(sceneWidth), s.Height(func() float32 { return sceneWidth() / 3 }),
			s.AlignSelf(func() s.Alignment {
				if compact.Get() {
					return s.End
				}
				return s.Center
			}), s.Overflow(s.Clip)).Children(func() {
			// Each outgoing layer keeps its current pose and opacity on
			// interruption. A content replacement would restart at full opacity.
			ui.DynamicOn(func() *ui.Bitmap { return hero.scene.Get().bitmap }, func(bitmap *ui.Bitmap) {
				ui.Image(bitmap).Fit(ui.Contain).Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Opacity(func() float32 { return hero.scene.Get().opacity }),
					s.Enter(s.X(12), s.Opacity(0)), s.Exit(s.X(-8), s.Opacity(0)),
					ui.Animate(&ui.Transition{Pose: true, Opacity: true,
						Animation: ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(.22, .61, .36, 1)}}),
				)
			})
		})
	})
}

type heroHeading struct {
	title string
	flag  *ui.SVG
}

func (a *Home) heroHeading(route Route, configured bool) heroHeading {
	if !configured {
		return heroHeading{title: a.Tr("导入第一份配置")}
	}
	switch {
	case route.Mode == "direct":
		return heroHeading{title: a.Tr("直连")}
	case route.Node != "":
		name := ExtractName(route.Node)
		h := heroHeading{title: name.Name}
		if CanProbeNode(route.Node) && !strings.EqualFold(route.Node, "DIRECT") {
			h.flag = FlagSVG(name.Code)
		}
		return h
	case route.Group != "":
		return heroHeading{title: ExtractName(route.Group).Name}
	case a.Data.Get() == nil:
		return heroHeading{title: a.Tr("未连接")}
	default:
		return heroHeading{title: a.Tr("暂无节点")}
	}
}

func (a *Home) heroRoute(pal *Palette, route ui.Reader[Route], width func() float32) {
	source := ui.NewMemo(a.Source)
	heading := ui.NewMemo(func() heroHeading { return a.heroHeading(route.Get(), source.Get().Configured) })
	hasFlag := func() bool { return heading.Get().flag != nil }
	titleSize := func() float32 { return fontPx(min(54, max(30, width()*.046))) }
	// When a flag appears or disappears, each heading keeps its own text origin.
	ui.DynamicOn(hasFlag, func(flagged bool) {
		ui.Row().Style(homeFade, s.Width(s.Fill), s.TextColor(pal.Text), s.Height(func() float32 { return titleSize() * 1.35 }),
			s.Align(s.Center), s.Gap(func() float32 { return titleSize() * .25 })).Children(func() {
			if flagged {
				ui.Image(func() ui.ImageSource { return heading.Get().flag }).ContentTransition(HomeContent).
					Style(s.Width(titleSize), s.Height(titleSize), s.NoShrink(true), s.TextColor(pal.TextMuted))
			}
			ui.Text(func() string { return heading.Get().title }).ContentTransition(HomeContent).
				Style(s.FontSize(titleSize), s.LineHeight(1.35), s.FontWeight(680),
					s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		})
	})
	// Center both leading icons under the flag as its size follows the window and font.
	indent := ui.AnimateTo(func() float32 {
		if hasFlag() {
			return 1
		}
		return 0
	}, HomeMotion)
	metaRow := s.Of(s.Width(s.Fill), s.MinWidth(0), s.Height(max(32, fontPx(22)+8)),
		s.Gap(heroMetaGap), s.Align(s.Center), s.PaddingLeft(func() float32 {
			return indent.Get() * (titleSize() - heroMetaIcon) / 2
		}))
	a.heroBreadcrumbs(pal, metaRow, source, route)
	a.heroNetwork(pal, metaRow, route)
}

func (a *Home) heroNetwork(pal *Palette, metaRow s.Attr, route ui.Reader[Route]) {
	probe := ui.NewMemo(func() bool {
		return CanProbeNode(route.Get().Node) && a.Online()
	})
	ui.Row().Style(metaRow, s.MarginTop(8), homeFade).Children(func() {
		Symbol("globe", heroMetaIcon).Style(s.TextColor(pal.TextMuted))
		operator := ui.NewMemo(func() string {
			if a.Platform != "" && !a.Online() {
				return "YumeBox · " + a.Platform
			}
			h := a.LastChecks.Get()
			label := h.Operator
			if h.ExitPending || h.OperatorPending {
				label = "···"
			} else if label == "" {
				label = a.Tr("未知运营商")
			}
			if h.Remote {
				return a.Tr("本机") + " · " + label
			}
			return label
		})
		// Animate the flex basis so the label can still shrink beside the probe on every frame.
		font := heroText()
		basis := ui.AnimateTo(func() float32 {
			return ui.Current().ShapeText(operator.Get(), font, 0).Width
		}, HomeMotion)
		ui.Text(operator).ContentTransition(HomeContent).Style(font, s.Basis(basis.Get),
			s.TextColor(pal.Text), s.Overflow(s.Clip)).TooltipTruncated()
		ui.Show(probe, func() {
			ui.Box().Style(homeFade, s.NoShrink(true), s.Width(1), s.Height(18), s.Margin(0, 4), s.Background(pal.CardBorder))
			a.heroProbe(pal, route)
		})
	})
}

func (a *Home) heroProbe(pal *Palette, route ui.Reader[Route]) {
	running := func() bool { return a.HomeDelay.Get() == nil }
	ui.ButtonBase().Key("home-probe").Label(a.Tr("测速")).Tooltip(func() string {
		return a.Tr("测速") + " · " + route.Get().Node
	}).Style(
		s.Align(s.Center), s.Gap(heroMetaGap), s.Height(s.Fill), s.Radius(8), s.Padding(0, 4, 0, 0),
		s.NoShrink(true), s.Hover(s.Background(pal.RowHover)), s.Pressed(s.Background(pal.RowPressed)),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		s.TextColor(func() s.Color {
			if ms := a.HomeDelay.Get(); ms != nil {
				return pal.LatencyColor(measuredLatencyTone(*ms))
			}
			return pal.Accent
		}), ui.Animate(&ui.Transition{Colors: true, Opacity: true, Animation: navMotion}),
	).Children(func() {
		LatencyGauge(running, heroMetaIcon)
		ui.Text(func() string {
			if ms := a.HomeDelay.Get(); ms != nil {
				label, _ := MeasuredLatencyLabel(*ms)
				return a.Tr(label)
			}
			return "···"
		}).ContentTransition(ui.ContentTransition{Numeric: true, Animation: navMotion}).Style(
			heroText(), s.TextColor(pal.Text), s.FontFeatures("tnum"))
	}).OnClick(func() {
		if a.HomeDelay.Peek() != nil {
			a.NodeRev.Set(a.NodeRev.Peek() + 1)
		}
	})
}
