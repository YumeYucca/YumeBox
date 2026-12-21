// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"math"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/traffic"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// MyGo clips to circular arcs. Paint the remaining corner cutouts against
// the opaque content pane after the artwork or sparkline has been drawn.
func homeSurface(e ui.Element, pal *palette) ui.Element {
	return e.Radius(workspaceCardRadius).Clip().DrawOver(func(p *ui.Painter, r ui.Rect) {
		span := min(24, r.W/2, r.H/2)
		if span <= 0 {
			return
		}
		var path ui.Path
		corner := func(x, y, dx, dy float32) {
			// Collinear controls give zero curvature at each straight edge.
			// The mirrored halves meet with a common 45-degree tangent.
			path.Reset().MoveTo(x, y).LineTo(x+dx, y).
				CubeTo(x+.66*dx, y, x+.38*dx, y, x+.19*dx, y+.19*dy).
				CubeTo(x, y+.38*dy, x, y+.66*dy, x, y+dy).Close()
			p.FillPath(&path, pal.card)
		}
		corner(r.X, r.Y, span, span)
		corner(r.X+r.W, r.Y, -span, span)
		corner(r.X+r.W, r.Y+r.H, -span, -span)
		corner(r.X, r.Y+r.H, span, -span)
	})
}

func (a *workspace) homeDashboard(pal *palette, metrics *traffic.Metrics, height float32) {
	bannerHeight := height * 2 / 3
	homeSurface(ui.Box(appCtx.Key("home-banner")), pal).FillWidth().Height(bannerHeight).Shrink(0).Children(func() {
		ui.Image(appCtx, homeArtwork).Absolute().Left(0).Top(0).Fill().
			Fit(ui.Cover).ObjectPosition(.64, .43).PassThrough()
	})

	tk := theme.TokensOf(appCtx)
	column := max(164, fontPx(138)+26)
	ui.Row(appCtx).FillWidth().Wrap().AlignContent(ui.Stretch).AlignItems(ui.Stretch).Gap(workspaceCardGap).
		MinHeight(max(0, height-bannerHeight-workspaceCardGap)).Children(func() {
		a.homeRate(pal, metrics, true, tk.Info, column)
		a.homeRate(pal, metrics, false, tk.Purple, column)
		ui.Column(appCtx).Grow(1).Basis(column).MinWidth(0).Gap(workspaceCardGap).Children(func() {
			a.homeLaunchControls(pal)
			a.homeMemory(pal)
		})
	})
}

func (a *workspace) homeRate(pal *palette, m *traffic.Metrics, download bool, color ui.Color, width float32) {
	title, icon, rate, total := "上传", "up", m.Up, m.UploadTotal
	if download {
		title, icon, rate, total = "下载", "down", m.Down, m.DownloadTotal
	}
	speed, sum := formatBytes(rate)+"/s", a.tr("累计"+title)+" "+formatBytes(total)
	card := layout.Block(appCtx.Key("home-"+icon), layout.BlockProps{Variant: layout.BlockFilled})
	homeSurface(card, pal).Grow(1).Basis(width).Shrink(1).MinWidth(0).MinHeight(116).
		Padding(12, 14).Justify(ui.SpaceBetween).Gap(6).Label(a.tr(title) + " · " + speed + " · " + sum).Tooltip(a.tr("流量统计"))
	card.Children(func() {
		plot := ui.Box(appCtx).Absolute().Left(0).Top(0).Fill().PassThrough()
		homeSparkline(plot, m, download, color)
		ui.Row(appCtx).AlignItems(ui.Center).Gap(6).Children(func() {
			symbol(icon, fontPx(15)).TextColor(color)
			ui.Text(appCtx, a.tr(title)).FontSize(fontPx(13)).FontWeight(500).TextColor(pal.text).SingleLine()
		})
		ui.Text(appCtx, speed).FontSize(fontPx(21)).FontWeight(650).FontFeatures("tnum").TextColor(pal.text).SingleLine().Tooltip(speed)
		ui.Text(appCtx, sum).FontSize(fontPx(12)).FontFeatures("tnum").TextColor(pal.textMuted).SingleLine().Tooltip(sum)
	})
}

type homeTrend struct {
	sampled time.Time
	points  [traffic.SampleCount + 1]int64
	scale   float32
}

func directionRate(sample traffic.Rate, download bool) int64 {
	if download {
		return sample.Down
	}
	return sample.Up
}

func homeSparkline(plot ui.Element, m *traffic.Metrics, download bool, color ui.Color) {
	trend := ui.Local(plot, "trend", func() homeTrend { return homeTrend{} })
	if trend.sampled != m.Sampled {
		// Keep one outgoing sample so the left edge can slide out of view.
		shift := !trend.sampled.IsZero() && m.Sampled.After(trend.sampled)
		trend.sampled = m.Sampled
		trend.points[0] = trend.points[1]
		var peak, sum, squares float64
		for i, rate := range m.Rates {
			v := directionRate(rate, download)
			if i+2 < len(trend.points) && trend.points[i+2] != v {
				shift = false
			}
			trend.points[i+1] = v
			f := float64(v)
			peak = max(peak, f)
			sum += f
			squares += f * f
		}
		trend.scale = 0
		if peak > 0 {
			// Stable rates occupy the lower third. Bursts use 65% of the card.
			const n = traffic.SampleCount
			mean := sum / n
			std := math.Sqrt(max(0, (squares-sum*mean)/(n-1)))
			band := .65
			if std < .15*mean {
				band = 1.0 / 3
			}
			trend.scale = float32(band / peak)
			if shift && std > 0 {
				plot.Jump("slide", 0)
			} else {
				plot.Jump("slide", 1)
			}
		}
	}
	if trend.scale == 0 {
		return
	}
	offset := plot.AnimateTo("slide", 1, ui.Animation{Duration: 360 * time.Millisecond, Ease: ui.Linear})
	plot.Draw(func(p *ui.Painter, r ui.Rect) {
		var xs, ys [traffic.SampleCount + 1]float32
		for i, v := range trend.points {
			xs[i] = (float32(i) - offset) / (traffic.SampleCount - 1)
			ys[i] = min(.65, float32(v)*trend.scale)
		}
		p.FillPath(chart.Area(r, xs[:], nil, ys[:], chart.CurveMonotone), color.Alpha(.10))
		p.StrokePath(chart.Line(r, xs[:], ys[:], chart.CurveMonotone), 2, color)
	})
}

func (a *workspace) homeMemory(pal *palette) {
	value := "—"
	if bytes := a.coreMemory.Get(); bytes > 0 {
		value = formatBytes(bytes)
	}
	homeSurface(workspaceCard(pal), pal).Grow(1).MinHeight(max(56, fontPx(40)+16)).Padding(8, 14).Gap(3).Justify(ui.Center).Children(func() {
		ui.Row(appCtx).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(appCtx, lucide.MemoryStick()).FontSize(fontPx(15)).TextColor(pal.textMuted).Shrink(0)
			ui.Text(appCtx, a.tr("内核内存")).MinWidth(0).FontSize(fontPx(12)).TextColor(pal.textMuted).SingleLine()
		})
		ui.Text(appCtx, value).FontSize(fontPx(15)).FontWeight(600).FontFeatures("tnum").TextColor(pal.text).SingleLine()
	})
}

func (a *workspace) homeLaunchControls(pal *palette) {
	appCtx.Key("home-launch")
	homeSurface(workspaceCard(pal), pal).Row().Grow(1).MinHeight(max(56, fontPx(40)+16)).Padding(8, 14).Gap(8).AlignItems(ui.Center).Children(func() {
		remote := a.remote.Get()
		mode := a.activeNetwork()
		on := mode != ""
		title, value, label := mode, a.tr(a.status()), "启动服务"
		dot := pal.textFaint
		switch {
		case remote:
			title, value, dot = "外部控制器", a.connected.Get(), pal.success
		case on:
			elapsed := max(0, int(a.clock.Get().Sub(a.local.Get().Started).Seconds()))
			value = fmt.Sprintf("%02d:%02d:%02d", elapsed/3600, elapsed/60%60, elapsed%60)
			label, dot = "停止服务", pal.success
		default:
			mode = a.cfg.Get().Network
			title = mode
			if a.local.Get().Phase == engine.Failed {
				dot = pal.danger
			}
			if _, ok := a.library.Get().Current(); !ok {
				value, label = a.tr("添加配置"), "添加配置"
			}
		}
		ui.Column(appCtx).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(appCtx).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Box(appCtx).Size(7, 7).Radius(4).Shrink(0).Background(dot)
				ui.Text(appCtx, a.tr(title)).MinWidth(0).FontSize(fontPx(12)).TextColor(pal.textMuted).SingleLine().Tooltip(a.tr(title))
			})
			ui.Text(appCtx, value).FontSize(fontPx(15)).FontWeight(600).FontFeatures("tnum").TextColor(pal.text).SingleLine().Tooltip(value)
		})
		if remote {
			return
		}
		disabled := a.networkDisabled(mode)
		sw := switchControl("home-network-"+label, &on, a.tr(label), theme.Middle).
			Tooltip(a.tr(label) + " · " + a.tr(mode)).Disabled(disabled)
		if sw.Changed() && !disabled {
			a.toggleNetwork(mode)
		}
	})
}
