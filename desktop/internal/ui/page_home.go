// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/proxy"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func greeting(now time.Time) string {
	switch h := now.Hour(); {
	case h >= 5 && h < 12:
		return "Good morning"
	case h >= 12 && h < 18:
		return "Good afternoon"
	case h >= 18:
		return "Good evening"
	default:
		return "Good night"
	}
}

func (a *workspace) home() {
	ui.DynamicOn(a.cfg.Get, func(cfg storage.Settings) {
		if !cfg.Classic {
			a.overview(cfg)
			return
		}
		ui.Column().Style(stretch, s.MinHeight(0), s.Padding(0, 16, 15, 16), pageIn).Children(func() {
			ui.Column().Style(stretch, s.MinHeight(0), s.Radius(30), s.Background(sheet), s.Overflow(s.Clip), softShadow).Children(func() {
				ui.Column().Style(stretch, s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
					a.art(cfg, func() *ui.Bitmap { return a.picture.Get().full })
					if !cfg.Classic {
						ui.Box().Style(overlay, ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{At: 0, Color: sheet.Alpha(0)}, {At: .52, Color: sheet.Alpha(0)}, {At: .83, Color: sheet.Alpha(.87)}, {At: .99, Color: sheet}}}))
					}
					ui.Row().Style(row, s.Padding(20, 23)).Children(func() { a.stateBadge(); ui.Spacer(); a.heroSettings(cfg) })
					ui.Spacer()
					if !cfg.Classic {
						a.runtimeRow()
					}
				})
				if cfg.Classic {
					ui.Box().Style(s.Margin(14, 24, 4, 24), s.Padding(8, 0), s.Radius(20), s.Background(wash)).Children(a.runtimeRow)
				}
				a.homeCopy(cfg)
			})
		})
	})
}

func (a *workspace) heroSettings(cfg storage.Settings) {
	button := ui.Button("").Label(a.tr("管理配置")).Style(s.Padding(0, 15), s.Height(38), s.Gap(9), s.MaxWidth(s.Percent(50)), s.Radius(19), s.BorderWidth(0), s.Background(sheet), touch).OnClick(func() { a.navigate("配置") })
	if !cfg.Flat && !cfg.NoLens {
		button.Material(glass.Glass{Interactive: !cfg.Still})
	}
	button.Children(func() {
		symbol("scroll-text", 17)
		ui.Text(func() string {
			if a.remote.Get() {
				return a.tr("外部控制器")
			}
			if p, ok := a.library.Get().Current(); ok {
				return p.Name
			}
			return a.tr("尚未导入")
		}).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(s.Semibold))
		symbol("list", 14)
	})
}

func (a *workspace) runtimeRow() {
	ui.Row().Style(row, s.Padding(10, 34, 8, 34), s.Gap(24), s.TextColor(ink)).Children(func() {
		for _, down := range []bool{true, false} {
			parts := func() []string {
				m := a.metrics.Get()
				n := m.Up
				if down {
					n = m.Down
				}
				return strings.Fields(formatBytes(n))
			}
			arrow := "up"
			if down {
				arrow = "down"
			}
			ui.Row().Style(row, s.Gap(6)).Children(func() {
				ui.Icon(symbols[arrow]).Style(s.Width(19), s.Height(19), s.TextColor(accent))
				ui.Text(func() string { return parts()[0] }).Style(s.FontSize(28), s.FontWeight(s.Bold), s.LetterSpacing(-.8))
				ui.Text(func() string { return parts()[1] + "/s" }).Style(muted)
			})
		}
		ui.Spacer()
		ui.Column().Style(s.Gap(5), s.Align(s.End), s.MaxWidth(s.Percent(46)), s.Cursor(s.CursorPointer)).OnClick(func() { a.navigate("代理") }).Children(func() {
			ui.Row().Style(row, s.Gap(7)).Children(func() {
				symbol("rocket", 16)
				ui.Text(func() string {
					if snap := a.data.Get(); snap != nil {
						if node := snap.Proxies[a.group.Get()].Now; node != "" {
							return node
						}
					}
					return a.tr("选择节点")
				}).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.FontSize(16))
			})
			ui.Text(func() string {
				st := a.local.Get()
				if a.remote.Get() {
					return a.connected.Get()
				}
				if st.Phase == engine.Running && !st.Preview {
					return time.Since(st.Started).Truncate(time.Second).String() + "  ·  " + fmt.Sprint(len(a.metrics.Get().Connections)) + " " + a.tr("连接")
				}
				return a.kernelLabel()
			}).Style(muted, s.SingleLine(true))
		})
	})
}

func (a *workspace) homeCopy(cfg storage.Settings) {
	ui.Column().Style(s.NoShrink(true), s.Padding(8, 34, 26, 34), s.Gap(10)).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Column().Style(stretch, s.Gap(5)).Children(func() {
				ui.Text(func() string {
					if cfg.Classic {
						return "YumeBox"
					}
					return greeting(a.clock.Get())
				}).Style(s.FontSize(32), s.FontWeight(s.Bold), s.LetterSpacing(-.8), s.TextColor(accent))
				ui.Text(cfg.Quote).Style(s.FontSize(17), s.FontWeight(s.Medium), s.TextColor(ink), s.MaxLines(2))
				if cfg.Author != "" {
					ui.Text("—  "+cfg.Author).Style(muted, s.SingleLine(true))
				}
			})
			ui.Show(func() bool { _, ok := a.library.Get().Current(); return ok && !a.remote.Get() }, func() {
				ui.Column().Style(s.Align(s.End), s.Gap(6)).Children(func() {
					ui.Text(func() string {
						p, _ := a.library.Get().Current()
						if p.Total > 0 {
							return a.tr("剩余") + "  " + formatBytes(max(0, p.Total-p.Upload-p.Download))
						}
						return a.tr("已用") + "  " + formatBytes(p.Upload+p.Download)
					}).Style(s.FontWeight(s.Semibold))
					ui.Text(func() string {
						p, _ := a.library.Get().Current()
						if p.Expire > 0 {
							return time.UnixMilli(p.Expire).Format("2006.01.02") + "  " + a.tr("到期")
						}
						return a.kernelLabel()
					}).Style(muted)
				})
			})
		})
		ui.Row().Style(row, s.Padding(7, 0, 0, 0)).Children(func() {
			roundAction("settings-2", a.tr("网络设置"), func() { a.settingsTab.Set("网络与运行"); a.navigate("设置") })
			ui.DynamicOn(a.data.Get, func(snap *proxy.Snapshot) {
				if snap != nil && !a.local.Peek().Preview {
					if a.local.Peek().AccessMode != "" {
						ui.Text(a.tr("规则")).Style(muted)
						return
					}
					for _, mode := range []string{"rule", "global", "direct"} {
						label := map[string]string{"rule": "规则", "global": "全局", "direct": "直连"}[mode]
						btn := action(a.tr(label), func() { a.mode(mode) })
						if strings.EqualFold(snap.Mode, mode) {
							btn.Style(s.Background(accent.Alpha(.15)), s.TextColor(accent), s.FontWeight(s.Bold))
						}
					}
				} else {
					ui.Text(a.tr(cfg.Network)).Style(muted)
				}
			})
			ui.Spacer()
			ui.Show(func() bool { return a.local.Get().Phase == engine.Running && !a.local.Get().Preview }, func() { roundAction("redo-dot", a.tr("重载"), func() { a.start(false) }).Disabled(a.busy) })
			a.launchButton()
		})
	})
}

func (a *workspace) launchButton() {
	ui.DynamicOn(a.launchLabel, func(label string) {
		name := "play"
		if label == "停止代理" || label == "断开远端" || label == "取消" {
			name = "square"
		}
		if label == "导入配置" {
			name = "plus"
		}
		ui.PrimaryButton("").Label(a.tr(label)).Style(s.Height(52), s.MinWidth(166), s.Padding(0, 22), s.Radius(26), s.Gap(10), touch, s.Shadow(s.BoxShadow{Y: 5, Blur: 15, Color: accent.Alpha(.24)})).OnClick(a.toggle).Children(func() { symbol(name, 20); ui.Text(a.tr(label)).Style(s.FontWeight(s.Bold), s.FontSize(16)) })
	})
}

func (a *workspace) launchLabel() string {
	if a.busy.Get() || !a.restartAt.IsZero() {
		return "取消"
	}
	if a.remote.Get() {
		return "断开远端"
	}
	if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
		return "停止代理"
	}
	if a.library.Get().Active == "" {
		return "导入配置"
	}
	return "启动代理"
}
