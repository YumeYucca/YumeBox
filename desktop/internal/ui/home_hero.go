// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/features/connectivity"
	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/webp" // Register WebP with mygo's image.Decode.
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

func (a *workspace) checkHomeNode(route serviceRoute, live bool) {
	client := a.client
	a.homeDelay.Set(nil)
	ctx, cancel := context.WithCancel(a.background)
	ui.OnCleanup(cancel)
	a.workers.Go(func() {
		for ctx.Err() == nil {
			probe, stop := context.WithTimeout(ctx, connectivity.CheckTimeout)
			ms := client.Probe(probe, proxy.Member(route.node))
			stop()
			a.update(func() {
				if ctx.Err() == nil && route == a.serviceRoute() {
					a.homeDelay.Set(&ms)
				}
			})
			if !live {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(15 * time.Second):
			}
		}
	})
}

func (a *workspace) homeHero(pal *palette, width func() float32, compact ui.Reader[bool]) {
	route := ui.NewMemo(a.currentRoute)
	dir := "regions/"
	if pal.dark {
		dir += "dark/"
	}
	art := ui.NewAsync(func() string {
		return homeRegion(route.Get().node)
	}, func(_ context.Context, region string) (ui.ImageSource, error) {
		return loadBitmap(dir + region + ".webp"), nil
	})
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
			ui.Dynamic(func() { a.heroRoute(pal, route.Get(), width) })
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
			}), s.Opacity(func() float32 {
				if route.Get().mode == "direct" {
					return .28
				}
				if !a.remote.Get() && a.local.Get().Phase != engine.Running {
					return .55
				}
				return 1
			})).Children(func() {
			ui.Image(art).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	})
}

func (a *workspace) heroRoute(pal *palette, route homeRoute, width func() float32) {
	snap := a.data.Get()
	profile, configured := a.library.Get().Current()
	remote := a.remote.Get()
	title := a.tr("导入第一份配置")
	if configured || remote {
		title = a.tr("未连接")
	}
	group, node := route.group, route.node
	var flag *ui.SVG
	var path []string
	if snap != nil && (configured || remote) {
		path = homePolicyPath(snap, route)
		switch {
		case route.mode == "direct":
			title = a.tr("直连")
		case node != "":
			name := extractFlaggedName(node)
			title = name.name
			if canProbeNode(node) && !strings.EqualFold(node, "DIRECT") {
				flag = flagSVG(name.code)
			}
		case group != "":
			title = extractFlaggedName(group).name
		default:
			title = a.tr("暂无节点")
		}
	}
	titleSize := func() float32 { return fontPx(min(54, max(30, width()*.046))) }
	ui.Row().Style(s.Width(s.Fill), s.TextColor(pal.text), s.Height(func() float32 { return titleSize() * 1.35 }),
		s.Align(s.Center), s.Gap(func() float32 { return titleSize() * .25 })).Children(func() {
		if flag != nil {
			ui.Image(flag).Style(s.Width(titleSize), s.Height(titleSize), s.NoShrink(true), s.TextColor(pal.textMuted))
		}
		ui.Text(title).Style(s.FontSize(titleSize), s.LineHeight(1.35), s.FontWeight(680),
			s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
	})
	metaHeight := max(32, fontPx(22)+8)
	if remote {
		homeBreadcrumbs(pal, "server", a.connected.Get(), path, metaHeight)
	} else if configured {
		homeBreadcrumbs(pal, "folder", profile.Name, path, metaHeight)
	} else {
		ui.Row().Style(s.Width(s.Fill), s.MarginTop(20), s.Height(metaHeight), s.Align(s.Center)).Children(func() {
			heroLabel(a.tr("拖入 YAML 文件，或添加订阅链接。"), pal.textMuted)
		})
	}
	ui.Row().Style(s.Width(s.Fill), s.MarginTop(14), s.Height(metaHeight), s.Align(s.Center), s.Gap(8)).Children(func() {
		if !remote {
			symbol("globe", 17).Style(s.TextColor(pal.textMuted))
			ui.Text(func() string {
				h := a.lastChecks.Get()
				if h.exitPending {
					return "···"
				}
				if h.operator == "" {
					return a.tr("未知运营商")
				}
				return h.operator
			}).Style(s.MinWidth(0), s.FontSize(fontPx(15)), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		}
		if !canProbeNode(node) || (!remote && a.local.Get().Phase != engine.Running) {
			return
		}
		if !remote {
			ui.Box().Style(s.NoShrink(true), s.Width(1), s.Height(18), s.Margin(0, 4), s.Background(pal.cardBorder))
		}
		running := func() bool { return a.homeDelay.Get() == nil }
		ui.ButtonBase().Key("home-probe").Label(a.tr("测速")).Tooltip(a.tr("测速")+" · "+node).Style(
			s.Align(s.Center), s.Gap(6), s.Height(metaHeight), s.Radius(8), s.Padding(0, 4), s.NoShrink(true), s.Hover(s.Background(pal.rowHover)),
			s.TextColor(func() s.Color {
				if ms := a.homeDelay.Get(); ms != nil {
					return pal.latencyColor(measuredLatencyTone(*ms))
				}
				return pal.accent
			}), ui.Animate(&ui.Transition{Colors: true, Animation: navMotion}),
		).Children(func() {
			latencyGauge(running, 16)
			ui.Text(func() string {
				if ms := a.homeDelay.Get(); ms != nil {
					label, _ := measuredLatencyLabel(*ms)
					return a.tr(label)
				}
				return "···"
			}).ContentTransition(ui.ContentTransition{Numeric: true, Animation: navMotion}).Style(
				s.FontSize(fontPx(15)), s.FontFeatures("tnum"), s.TextColor(pal.text), s.SingleLine(true))
		}).OnClick(func() {
			if a.homeDelay.Peek() != nil {
				a.nodeRev.Set(a.nodeRev.Peek() + 1)
			}
		})
	})
}
