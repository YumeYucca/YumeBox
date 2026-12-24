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
	"strconv"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/connectivity"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	serviceIcons = func() [len(connectivity.Services)]*ui.SVG {
		var icons [len(connectivity.Services)]*ui.SVG
		for i, service := range connectivity.Services {
			icons[i] = glyph("home-" + strings.ToLower(service.Name))
		}
		return icons
	}()
	exitVisible = glyph("home-eye")
	exitHidden  = glyph("home-blind")
)

type serviceRoute struct {
	homeRoute
	session uint64
	port    int
	network string
	remote  bool
}

type serviceRevisions [len(connectivity.Services)]int

type serviceHistory struct {
	remote      bool
	exit        string
	operator    string
	exitPending bool
	delays      [len(connectivity.Services)]delayHistory
}

type delayHistory struct {
	values [connectivity.SampleCount]int
	count  int
}

func (d *delayHistory) add(ms int) {
	d.values[d.count] = ms
	d.count++
}

func (d delayHistory) average() int {
	sum, successes := 0, 0
	for _, ms := range d.values[:d.count] {
		if ms > 0 {
			sum += ms
			successes++
		}
	}
	if successes == 0 {
		return 0
	}
	return sum / successes
}

func (a *workspace) serviceRoute() serviceRoute {
	if a.remote.Get() {
		// Service and exit checks stay on this device even when controlling another instance.
		return serviceRoute{homeRoute: a.currentRoute(), session: a.changed, remote: true}
	}
	st := a.local.Get()
	if st.Phase != engine.Running {
		return serviceRoute{}
	}
	return serviceRoute{homeRoute: a.currentRoute(), session: a.changed, port: st.Port, network: st.Mode}
}

// Watch navigation outside the rebuildable dashboard. A theme or title bar
// change must not cancel an in-flight check or start a second round.
func (a *workspace) watchServiceChecks() {
	type request struct {
		home  bool
		route serviceRoute
	}
	ui.Watch(func() request {
		return request{home: a.page.Get() == "首页", route: a.serviceRoute()}
	}, func(q, prev request) {
		// Also recheck a live route changed from the tray or another page.
		changed := (q.route.port > 0 || q.route.remote && q.route.node != "") && q.route != prev.route
		if !q.home && !changed {
			a.lastChecks.Set(serviceHistory{})
			return
		}
		a.lastChecks.Set(serviceHistory{remote: q.route.remote, exitPending: true})
		a.checkExitAddress(q.route)
		for i := range connectivity.Services {
			ui.Watch(func() int { return a.checkRev.Get()[i] }, func(_, _ int) {
				a.checkService(q.route, i)
			})
		}
		if canProbeNode(q.route.node) {
			ui.Watch(a.nodeRev.Get, func(_, _ int) { a.checkHomeNode(q.route, q.home) })
		}
	})
}

func (a *workspace) checkExitAddress(route serviceRoute) {
	ctx, cancel := context.WithCancel(a.background)
	ui.OnCleanup(cancel)
	manager := a.geo
	a.workers.Go(func() {
		ip := connectivity.ExitAddress(ctx, route.port)
		operator := manager.ExitOperator(ip)
		a.update(func() {
			if ctx.Err() != nil || route != a.serviceRoute() {
				return
			}
			h := a.lastChecks.Peek()
			h.exit, h.operator, h.exitPending = ip, operator, false
			a.lastChecks.Set(h)
		})
	})
}

func (a *workspace) checkService(route serviceRoute, i int) {
	h := a.lastChecks.Peek()
	h.delays[i] = delayHistory{}
	a.lastChecks.Set(h)
	ctx, cancel := context.WithCancel(a.background)
	ui.OnCleanup(cancel)
	a.workers.Go(func() {
		connectivity.CheckService(ctx, route.port, connectivity.Services[i].URL, func(ms int) {
			a.update(func() {
				if ctx.Err() != nil || route != a.serviceRoute() {
					return
				}
				next := a.lastChecks.Peek()
				next.delays[i].add(ms)
				a.lastChecks.Set(next)
			})
		})
	})
}

func (a *workspace) homeServices(pal *palette, width func() float32, compact ui.Reader[bool]) {
	summary := homeSummaryStyle(pal)
	ui.Column().Key("home-services").Style(s.MinWidth(0), s.Padding(homeSectionPadding, 0), s.Gap(homeSectionGap)).Children(func() {
		// The address and privacy button arrive independently of the samples.
		homeSectionHeader().Children(func() {
			ui.Text(a.tr("服务检测")).Style(summary, s.NoShrink(true), s.TextColor(pal.text))
			a.homeExitAddress(pal, compact, summary)
		})
		a.serviceGrid(pal, width)
	})
}

func (a *workspace) homeExitAddress(pal *palette, compact ui.Reader[bool], summary s.Attr) {
	history := a.lastChecks
	address := func() string {
		h := history.Get()
		switch {
		case h.exitPending:
			return "···"
		case h.exit == "":
			return a.tr("检测失败")
		case a.hideExit.Get():
			return "•••.•••.•••.•••"
		default:
			return h.exit
		}
	}
	ui.Row().Style(s.MarginLeft(s.AutoMargin), s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.MaxWidth(s.Fill)).Children(func() {
		ui.Show(func() bool {
			h := history.Get()
			return !h.exitPending && h.exit != ""
		}, func() {
			ui.Dynamic(func() {
				icon, label := exitVisible, a.tr("隐藏地址")
				if a.hideExit.Get() {
					icon, label = exitHidden, a.tr("显示地址")
				}
				roundButton(pal, "exit-privacy", label).Style(homeFade, s.Width(28), s.NoShrink(true), s.Radius(8)).Children(func() {
					ui.Icon(icon).Style(s.Width(17), s.Height(17))
				}).OnClick(func() { a.hideExit.Set(!a.hideExit.Peek()) })
			})
		})
		ui.Show(func() bool { return !compact.Get() || history.Get().remote }, func() {
			ui.Text(func() string {
				if !history.Get().remote {
					return a.tr("出口 IP")
				}
				if compact.Get() {
					return a.tr("本机")
				}
				return a.tr("本机出口 IP")
			}).Style(summary, s.NoShrink(true))
		})
		// Remount on privacy changes so a revealed address never fades through the mask.
		ui.DynamicOn(a.hideExit.Get, func(hidden bool) {
			label := ui.Text(address).Key("exit-address").Style(summary, s.MinWidth(0), s.Ellipsis("…"), s.MaxWidth(func() float32 {
				if compact.Get() {
					return 150
				}
				return 300
			}))
			if hidden {
				label.ContentTransition(homeContent).Style(s.Overflow(s.Clip), ui.Animate(&ui.Transition{Width: true, Animation: homeMotion}))
			}
		})
	})
}

func (a *workspace) serviceGrid(pal *palette, width func() float32) {
	const icon = 18
	const gap = 4
	const badgePad = 6
	const padX, padY = 10, 8
	const minGutter = padX + 4
	nameFont := s.Of(s.FontSize(fontPx(14)), s.FontWeight(500), s.SingleLine(true))
	badgeFont := s.Of(s.FontSize(fontPx(11)), s.FontWeight(550), s.SingleLine(true))
	type item struct {
		name, region string
		tint         s.Color
	}
	var items [len(connectivity.Services)]item
	cell := fontPx(130)
	for i, service := range connectivity.Services {
		entry := item{a.tr(service.Name), a.tr("国际"), pal.success}
		if service.Domestic {
			entry.region, entry.tint = a.tr("国内"), pal.accent
		}
		items[i] = entry
		nameW := ui.Current().ShapeText(entry.name, nameFont, 0).Width
		badgeW := ui.Current().ShapeText(entry.region, badgeFont, 0).Width
		cell = max(cell, icon+2*gap+nameW+badgeW+2*badgePad+2)
	}
	columns := ui.NewMemo(func() int {
		room := width()
		for _, n := range []int{4, 2} {
			if room >= float32(n)*cell+float32(n-1)*(2*minGutter+1) {
				return n
			}
		}
		return 1
	})
	ui.Column().Style(s.Gap(homeSectionGap)).Children(func() {
		ui.Dynamic(func() {
			cols := columns.Get()
			gutter := func() float32 {
				if cols == 1 {
					return 0
				}
				w := width()
				room := (w-float32(cols)*cell)/float32(cols-1) - 1
				return min(24, w*.026, max(minGutter, room/2))
			}
			for start := 0; start < len(items); start += cols {
				if start > 0 {
					workspaceRule(pal)
				}
				ui.Row().Style(s.MinWidth(0), s.Align(s.Stretch), s.Gap(gutter)).Children(func() {
					for i := start; i < start+cols; i++ {
						if i > start {
							ui.Box().Style(s.NoShrink(true), s.Width(1), s.Margin(4, 0), s.Background(pal.divider))
						}
						entry := items[i]
						delay := ui.NewMemo(func() delayHistory { return a.lastChecks.Get().delays[i] })
						label := a.tr("重新检测") + " · " + entry.name
						// Extend the hit area into the gutters without shifting the content.
						ui.ButtonBase().Key("check-"+connectivity.Services[i].Name).Label(label).Tooltip(label).
							Disabled(func() bool { return delay.Get().count < connectivity.SampleCount }).
							Style(s.Direction(s.Vertical), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6), s.Align(s.Stretch),
								s.Padding(padY, padX), s.Margin(-padY, -padX), s.Radius(8),
								s.Hover(s.Background(pal.rowHover)), s.Pressed(s.Background(pal.rowPressed))).
							OnClick(func() {
								rev := a.checkRev.Peek()
								rev[i]++
								a.checkRev.Set(rev)
							}).Children(func() {
							ui.Row().Style(s.Gap(gap), s.Align(s.Center)).Children(func() {
								ui.Image(serviceIcons[i]).Style(s.Width(icon), s.Height(icon), s.NoShrink(true), s.TextColor(pal.text))
								ui.Text(entry.name).Style(nameFont, s.Grow(1), s.TextColor(pal.text), s.MinWidth(0), s.Ellipsis("…")).TooltipTruncated()
								ui.Text(entry.region).Style(badgeFont, s.Padding(2, badgePad), s.NoShrink(true), s.Radius(5),
									s.Background(entry.tint.Alpha(.09)),
									s.TextColor(entry.tint.Mix(pal.text, .32)))
							})
							serviceReading(pal, delay)
						})
					}
				})
			}
		})
	})
}

func serviceReading(pal *palette, delay ui.Reader[delayHistory]) {
	// Keep the same line box for placeholders, failures and measured values.
	type reading struct {
		label string
		tone  s.Color
		unit  bool
	}
	value := ui.NewMemo(func() reading {
		d := delay.Get()
		if ms := d.average(); ms > 0 {
			return reading{strconv.Itoa(ms), pal.latencyColor(measuredLatencyTone(ms)), true}
		}
		if d.count > 0 {
			return reading{"×", pal.danger, false}
		}
		return reading{"···", pal.textMuted, false}
	})
	tone := func() s.Color { return value.Get().tone.Mix(pal.text, .16) }
	// Successive samples can arrive less than a tenth of a second apart.
	sampleMotion := ui.Animation{Duration: 90 * time.Millisecond, Ease: ui.EaseOut}
	ui.Row().Style(s.Height(fontPx(22)), s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.MinWidth(0)).Children(func() {
		ui.Row().Style(s.MinWidth(fontPx(48)), s.Gap(3), s.Align(s.Center), s.NoShrink(true), s.TextColor(tone),
			ui.Animate(&ui.Transition{Colors: true, Animation: sampleMotion})).Children(func() {
			ui.Text(func() string { return value.Get().label }).ContentTransition(ui.ContentTransition{Animation: sampleMotion}).
				Style(s.FontSize(fontPx(16)), s.LineHeight(1.375), s.FontWeight(650), s.FontFeatures("tnum"), s.SingleLine(true))
			ui.Show(func() bool { return value.Get().unit }, func() {
				ui.Text("ms").Style(s.FontSize(fontPx(12)), s.FontWeight(550), s.SingleLine(true),
					s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Opacity: true, Position: true, Animation: sampleMotion}))
			})
		})
		const slots = connectivity.SampleCount
		const stripWidth = (slots-1)*homeDotPitch + homeDotDiameter
		strip := ui.Box().Style(s.MarginLeft(s.AutoMargin), s.Width(stripWidth), s.MinWidth(0), s.Height(homeDotDiameter))
		ui.Effect(func() { _ = delay.Get(); strip.Repaint() })
		strip.Draw(func(p *ui.Painter, r ui.Rect) {
			d := delay.Get()
			size := min(float32(homeDotDiameter), r.W/float32(slots)*.75)
			step := (r.W - size) / float32(slots-1)
			for slot := range slots {
				color := pal.text.Alpha(.09)
				if slot < d.count {
					color = pal.latencyColor(measuredLatencyTone(d.values[slot]))
				}
				p.Fill(ui.Rect{X: r.X + float32(slot)*step, Y: r.Y + (r.H-size)/2, W: size, H: size}, color, size/2)
			}
		})
	})
}
