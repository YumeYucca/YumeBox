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
	"context"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/connectivity"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/webp" // Register WebP with mygo's image.Decode.
)

var (
	homeMotion  = ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseInOut}
	homeContent = ui.ContentTransition{Animation: homeMotion}
	homeFade    = s.Of(s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{Opacity: true, Animation: homeMotion}))
)

type homeRoute struct {
	group, node, mode string
}

func (a *workspace) currentRoute() homeRoute {
	snap := a.data.Get()
	if snap == nil {
		return homeRoute{}
	}
	route := homeRoute{group: a.group.Get(), mode: strings.ToLower(snap.Mode)}
	if route.mode == "direct" {
		route.node = "DIRECT"
		return route
	}
	if route.mode == "global" && snap.Proxies["GLOBAL"].All != nil {
		route.group = "GLOBAL"
	}
	route.node = snap.ExitNode(route.group)
	if snap.Proxies[route.node].All != nil {
		// A cycle or a group without a selection is not an exit node.
		route.node = ""
	}
	return route
}

var newYorkNode = regexp.MustCompile(`(?i)纽约|紐約|ニューヨーク|(^|[^a-z])(new[ _-]*york|nyc?)([^a-z]|$)`)

func homeRegion(node string) string {
	code := extractFlaggedName(node).code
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

func canProbeNode(node string) bool {
	return node != "" && !strings.EqualFold(node, "REJECT")
}

func (a *workspace) checkHomeNode(route serviceRoute) {
	client := a.client
	if client == nil {
		return
	}
	a.homeDelay.Set(nil)
	ctx, cancel := context.WithCancel(a.background)
	ui.OnCleanup(cancel)
	a.workers.Go(func() {
		first := true
		for ctx.Err() == nil {
			if first || a.page.Peek() == "首页" {
				first = false
				probe, stop := context.WithTimeout(ctx, connectivity.CheckTimeout)
				ms := client.Probe(probe, proxy.Member(route.node))
				stop()
				a.update(func() {
					if ctx.Err() == nil && route == a.serviceRoute() {
						a.homeDelay.Set(&ms)
					}
				})
			}
			timer := time.NewTimer(15 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	})
}

type heroScene struct {
	bitmap  *ui.Bitmap
	opacity float32
}

type heroState struct {
	route *ui.Memo[homeRoute]
	scene *ui.Async[heroScene]
}

// Keep the scene alive across page changes so selecting a proxy starts
// decoding its artwork before the user returns home.
func (a *workspace) newHeroState(pal *palette) heroState {
	route := ui.NewMemo(a.currentRoute)
	dir := "regions/"
	directOpacity, stoppedOpacity := float32(.28), float32(.55)
	if pal.dark {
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
	var recent [4]picture
	scene := ui.NewAsync(func() request {
		r := route.Get()
		q := request{homeRegion(r.node), 1}
		if r.mode == "direct" {
			q.opacity = directOpacity
		} else if !a.remote.Get() && a.local.Get().Phase != engine.Running {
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
			recent[i] = picture{q.region, loadBitmap(dir + q.region + ".webp")}
		}
		pic := recent[i]
		copy(recent[1:], recent[:i])
		recent[0] = pic
		return heroScene{pic.bitmap, q.opacity}, nil
	})
	return heroState{route, scene}
}

func (a *workspace) homeHero(pal *palette, width func() float32, compact ui.Reader[bool], hero heroState) {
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

func (a *workspace) heroHeading(route homeRoute, configured bool) heroHeading {
	if !configured {
		return heroHeading{title: a.tr("导入第一份配置")}
	}
	switch {
	case route.mode == "direct":
		return heroHeading{title: a.tr("直连")}
	case route.node != "":
		name := extractFlaggedName(route.node)
		h := heroHeading{title: name.name}
		if canProbeNode(route.node) && !strings.EqualFold(route.node, "DIRECT") {
			h.flag = flagSVG(name.code)
		}
		return h
	case route.group != "":
		return heroHeading{title: extractFlaggedName(route.group).name}
	case a.data.Get() == nil:
		return heroHeading{title: a.tr("未连接")}
	default:
		return heroHeading{title: a.tr("暂无节点")}
	}
}

func (a *workspace) heroRoute(pal *palette, route ui.Reader[homeRoute], width func() float32) {
	source := ui.NewMemo(a.heroSource)
	heading := ui.NewMemo(func() heroHeading { return a.heroHeading(route.Get(), source.Get().configured) })
	hasFlag := func() bool { return heading.Get().flag != nil }
	titleSize := func() float32 { return fontPx(min(54, max(30, width()*.046))) }
	// When a flag appears or disappears, each heading keeps its own text origin.
	ui.DynamicOn(hasFlag, func(flagged bool) {
		ui.Row().Style(homeFade, s.Width(s.Fill), s.TextColor(pal.text), s.Height(func() float32 { return titleSize() * 1.35 }),
			s.Align(s.Center), s.Gap(func() float32 { return titleSize() * .25 })).Children(func() {
			if flagged {
				ui.Image(func() ui.ImageSource { return heading.Get().flag }).ContentTransition(homeContent).
					Style(s.Width(titleSize), s.Height(titleSize), s.NoShrink(true), s.TextColor(pal.textMuted))
			}
			ui.Text(func() string { return heading.Get().title }).ContentTransition(homeContent).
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
	}, homeMotion)
	metaRow := s.Of(s.Width(s.Fill), s.MinWidth(0), s.Height(max(32, fontPx(22)+8)),
		s.Gap(heroMetaGap), s.Align(s.Center), s.PaddingLeft(func() float32 {
			return indent.Get() * (titleSize() - heroMetaIcon) / 2
		}))
	a.heroBreadcrumbs(pal, metaRow, source, route)
	a.heroNetwork(pal, metaRow, route)
}

func (a *workspace) heroNetwork(pal *palette, metaRow s.Attr, route ui.Reader[homeRoute]) {
	probe := ui.NewMemo(func() bool {
		return canProbeNode(route.Get().node) && (a.remote.Get() || a.local.Get().Phase == engine.Running)
	})
	ui.Row().Style(metaRow, s.MarginTop(8), homeFade).Children(func() {
		symbol("globe", heroMetaIcon).Style(s.TextColor(pal.textMuted))
		operator := ui.NewMemo(func() string {
			h := a.lastChecks.Get()
			label := h.operator
			if h.exitPending {
				label = "···"
			} else if label == "" {
				label = a.tr("未知运营商")
			}
			if h.remote {
				return a.tr("本机") + " · " + label
			}
			return label
		})
		// Animate the flex basis so the label can still shrink beside the probe on every frame.
		font := heroText()
		basis := ui.AnimateTo(func() float32 {
			return ui.Current().ShapeText(operator.Get(), font, 0).Width
		}, homeMotion)
		ui.Text(operator).ContentTransition(homeContent).Style(font, s.Basis(basis.Get),
			s.TextColor(pal.text), s.Overflow(s.Clip)).TooltipTruncated()
		ui.Show(probe, func() {
			ui.Box().Style(homeFade, s.NoShrink(true), s.Width(1), s.Height(18), s.Margin(0, 4), s.Background(pal.cardBorder))
			a.heroProbe(pal, route)
		})
	})
}

func (a *workspace) heroProbe(pal *palette, route ui.Reader[homeRoute]) {
	running := func() bool { return a.homeDelay.Get() == nil }
	ui.ButtonBase().Key("home-probe").Label(a.tr("测速")).Tooltip(func() string {
		return a.tr("测速") + " · " + route.Get().node
	}).Style(
		s.Align(s.Center), s.Gap(heroMetaGap), s.Height(s.Fill), s.Radius(8), s.Padding(0, 4, 0, 0),
		s.NoShrink(true), s.Hover(s.Background(pal.rowHover)), s.Pressed(s.Background(pal.rowPressed)),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		s.TextColor(func() s.Color {
			if ms := a.homeDelay.Get(); ms != nil {
				return pal.latencyColor(measuredLatencyTone(*ms))
			}
			return pal.accent
		}), ui.Animate(&ui.Transition{Colors: true, Opacity: true, Animation: navMotion}),
	).Children(func() {
		latencyGauge(running, heroMetaIcon)
		ui.Text(func() string {
			if ms := a.homeDelay.Get(); ms != nil {
				label, _ := measuredLatencyLabel(*ms)
				return a.tr(label)
			}
			return "···"
		}).ContentTransition(ui.ContentTransition{Numeric: true, Animation: navMotion}).Style(
			heroText(), s.TextColor(pal.text), s.FontFeatures("tnum"))
	}).OnClick(func() {
		if a.homeDelay.Peek() != nil {
			a.nodeRev.Set(a.nodeRev.Peek() + 1)
		}
	})
}
