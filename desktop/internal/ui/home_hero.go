// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"regexp"
	"strings"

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
	route.node = snap.Proxies[route.group].Now
	// Follow nested groups to display the actual exit node.
	for range len(snap.Groups) {
		next := snap.Proxies[route.node].Now
		if next == "" || next == route.node {
			break
		}
		route.node = next
	}
	return route
}

var newYorkNode = regexp.MustCompile(`(?i)纽约|紐約|ニューヨーク|(^|[^a-z])(new[ _-]*york|nyc?)([^a-z]|$)`)

func homeRegion(node string) string {
	// The New York illustration overrides the US-wide Golden Gate scene.
	if newYorkNode.MatchString(node) {
		return "us-ny"
	}
	switch code := extractFlaggedName(node).code; code {
	case "JP", "HK", "SG", "TW", "KR", "GB", "US", "DE":
		return strings.ToLower(code)
	case "UK":
		return "gb"
	default:
		return "default"
	}
}

func canProbeNode(node string) bool {
	return node != "" && !strings.EqualFold(node, "DIRECT") && !strings.EqualFold(node, "REJECT")
}

func (a *workspace) checkHomeNode(route serviceRoute) {
	client := a.client
	a.homeDelay.Set(nil)
	ctx, cancel := context.WithCancel(a.background)
	ui.OnCleanup(cancel)
	a.workers.Go(func() {
		probe, stop := context.WithTimeout(ctx, connectivity.CheckTimeout)
		defer stop()
		ms := client.Probe(probe, proxy.Member(route.node))
		a.update(func() {
			if ctx.Err() == nil && route == a.serviceRoute() {
				a.homeDelay.Set(&ms)
			}
		})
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
		ui.Column().Style(s.MinWidth(0), s.Align(s.Start), s.Gap(11), s.Width(func() float32 {
			if compact.Get() {
				return width()
			}
			return max(width()*.37, fontPx(246))
		})).Children(func() {
			ui.Dynamic(func() { a.heroRoute(pal, route.Get(), width) })
		})
		sceneWidth := func() float32 {
			if compact.Get() {
				return min(width(), 440)
			}
			return min(width()*.63, width()-fontPx(246))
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
	title, subtitle, icon := a.tr("导入第一份配置"), a.tr("拖入 YAML 文件，或添加订阅链接。"), "folder"
	if configured {
		title, subtitle, icon = profile.Name, a.tr(a.cfg.Get().Network), "globe"
	}
	group, node := route.group, route.node
	if snap != nil {
		switch {
		case route.mode == "direct":
			title = a.tr("直连")
		case node != "":
			title = extractFlaggedName(node).name
		case group != "":
			title = extractFlaggedName(group).name
		default:
			title = a.tr("暂无节点")
		}
		if a.remote.Get() {
			subtitle, icon = a.connected.Get(), "server"
		} else if configured {
			subtitle, icon = profile.Name, "folder"
		}
	}
	titleStyle := s.Of(s.Dynamic(func() s.Attr {
		return s.FontSize(fontPx(min(54, max(30, width()*.046))))
	}), s.FontWeight(680), s.TextColor(pal.text), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	ui.Text(title).Style(titleStyle, s.MaxWidth(s.Fill)).TooltipTruncated()
	ui.Row().Style(s.MaxWidth(s.Fill), s.MinHeight(30), s.Align(s.Center), s.Gap(8)).Children(func() {
		symbol(icon, 17).Style(s.TextColor(pal.textMuted))
		ui.Text(subtitle).Style(s.FontSize(fontPx(14)), s.FontWeight(500), s.TextColor(pal.text), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		if !canProbeNode(node) {
			return
		}
		ui.Box().Style(s.NoShrink(true), s.Width(1), s.Height(20), s.Margin(0, 4), s.Background(pal.cardBorder))
		ui.Dynamic(func() {
			ms := a.homeDelay.Get()
			label, tone := "···", latencyPing
			if ms != nil {
				label, tone = measuredLatencyLabel(*ms)
			}
			color := pal.latencyColor(tone)
			ui.ButtonBase().Key("home-probe").Label(a.tr("测速")).Tooltip(a.tr("测速")+" · "+node).Disabled(ms == nil).Style(
				s.Align(s.Center), s.Gap(7), s.Height(30), s.Radius(8), s.Padding(0, 4), s.NoShrink(true), s.Hover(s.Background(pal.rowHover)), s.Disabled(s.Opacity(.55)),
			).Children(func() {
				ui.Row().Style(s.Align(s.End), s.Gap(2)).Children(func() {
					for _, h := range []float32{6, 10, 14} {
						ui.Box().Style(s.Width(3), s.Height(h), s.Radius(1), s.Background(color))
					}
				})
				ui.Text(a.tr(label)).Style(s.FontSize(fontPx(14)), s.FontFeatures("tnum"), s.TextColor(pal.text), s.SingleLine(true))
			}).OnClick(func() { a.nodeRev.Set(a.nodeRev.Peek() + 1) })
		})
	})
}
