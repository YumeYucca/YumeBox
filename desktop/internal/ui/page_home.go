// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"strings"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/plugins/glass"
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

func (a *workspace) home(c *ui.Context, pal *palette, cfg model.Settings) {
	if !cfg.Classic {
		a.overview(c, pal, cfg)
		return
	}
	ui.Column(c).Grow(1).MinHeight(0).Padding(0, 16, 15, 16).Children(func() {
		raised(ui.Column(c).Grow(1).MinHeight(0).Radius(30).Background(pal.card).Clip(), pal).Children(func() {
			ui.Column(c).Grow(1).MinHeight(0).Children(func() {
				ui.Row(c).Padding(20, 23).AlignItems(ui.Center).Children(func() { a.stateBadge(c, pal); ui.Spacer(c); a.heroSettings(c, pal, cfg) })
				ui.Spacer(c)
			})
			ui.Box(c).Margin(14, 24, 4, 24).Padding(8, 0).Radius(20).Background(pal.chip).Children(func() { a.runtimeRow(c, pal) })
			a.homeCopy(c, pal, cfg)
		})
	})
}

func (a *workspace) heroSettings(c *ui.Context, pal *palette, cfg model.Settings) {
	btn := ui.ButtonBase(c.Key("hero-config")).Label(a.tr("管理配置")).Height(38).Padding(0, 15).Gap(9).MaxWidth(320).Radius(19).AlignItems(ui.Center)
	btn.Background(pal.card)
	if !cfg.Flat && !cfg.NoLens {
		btn.Material(glass.Glass{Style: glass.Clear, Interactive: !cfg.Still, Clarity: float32(cfg.Clarity)})
	}
	btn.Children(func() {
		symbol(c, "scroll-text", 17)
		title := a.tr("尚未导入")
		if a.remote.Get() {
			title = a.tr("外部控制器")
		} else if p, ok := a.library.Get().Current(); ok {
			title = p.Name
		}
		ui.Text(c, title).SingleLine().FontSize(14).FontWeight(600)
		symbol(c, "list", 14)
	})
	if btn.Clicked() {
		a.navigate("配置")
	}
}

func (a *workspace) runtimeRow(c *ui.Context, pal *palette) {
	ui.Row(c).Padding(10, 34, 8, 34).Gap(24).TextColor(pal.text).AlignItems(ui.Center).Children(func() {
		for _, down := range []bool{true, false} {
			m := a.metrics.Get()
			n := m.Up
			if down {
				n = m.Down
			}
			parts := strings.Fields(formatBytes(n))
			arrow := "up"
			if down {
				arrow = "down"
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, symbols[arrow]).Size(19, 19).TextColor(pal.accent)
				ui.Text(c, parts[0]).FontSize(28).FontWeight(700).LetterSpacing(-.8)
				unit := "/s"
				if len(parts) > 1 {
					unit = parts[1] + "/s"
				}
				ui.Text(c, unit).FontSize(13).TextColor(pal.textMuted)
			})
		}
		ui.Spacer(c)
		info := ui.Column(c).Gap(5).AlignItems(ui.End).MaxWidth(320).Cursor(ui.CursorPointer)
		info.Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				symbol(c, "rocket", 16)
				node := a.tr("选择节点")
				if snap := a.data.Get(); snap != nil {
					if name := snap.Proxies[a.group.Get()].Now; name != "" {
						node = name
					}
				}
				ui.Text(c, node).FontWeight(700).SingleLine().FontSize(16)
			})
			detail := a.kernelLabel()
			if a.remote.Get() {
				detail = a.connected.Get()
			} else if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
				detail = time.Since(st.Started).Truncate(time.Second).String() + "  ·  " + fmt.Sprint(len(a.metrics.Get().Connections)) + " " + a.tr("连接")
			}
			ui.Text(c, detail).FontSize(13).TextColor(pal.textMuted).SingleLine()
		})
		if info.Clicked() {
			a.navigate("代理")
		}
	})
}

func (a *workspace) homeCopy(c *ui.Context, pal *palette, cfg model.Settings) {
	ui.Column(c).Shrink(0).Padding(8, 34, 26, 34).Gap(10).Children(func() {
		ui.Row(c).Children(func() {
			ui.Column(c).Grow(1).Gap(5).Children(func() {
				title := greeting(a.clock.Get())
				if cfg.Classic {
					title = "YumeBox"
				}
				ui.Text(c, title).FontSize(32).FontWeight(700).LetterSpacing(-.8).TextColor(pal.accent)
				ui.Text(c, cfg.Quote).FontSize(17).FontWeight(500).TextColor(pal.text).MaxLines(2)
				if cfg.Author != "" {
					ui.Text(c, "—  "+cfg.Author).FontSize(13).TextColor(pal.textMuted).SingleLine()
				}
			})
			if p, ok := a.library.Get().Current(); ok && !a.remote.Get() {
				ui.Column(c).AlignItems(ui.End).Gap(6).Children(func() {
					usage := a.tr("已用") + "  " + formatBytes(p.Upload+p.Download)
					if p.Total > 0 {
						usage = a.tr("剩余") + "  " + formatBytes(max(0, p.Total-p.Upload-p.Download))
					}
					ui.Text(c, usage).FontWeight(600)
					expire := a.kernelLabel()
					if p.Expire > 0 {
						expire = time.UnixMilli(p.Expire).Format("2006.01.02") + "  " + a.tr("到期")
					}
					ui.Text(c, expire).FontSize(13).TextColor(pal.textMuted)
				})
			}
		})
		ui.Row(c).Padding(7, 0, 0, 0).AlignItems(ui.Center).Gap(8).Children(func() {
			set := roundAction(c, pal, "home-settings", "settings-2", a.tr("网络设置"))
			if set.Clicked() {
				a.openSettings("网络与运行")
			}
			if snap := a.data.Get(); snap != nil && !a.local.Get().Preview {
				for _, mode := range []string{"rule", "global", "direct"} {
					label := map[string]string{"rule": "规则", "global": "全局", "direct": "直连"}[mode]
					btn := actionBtn(c, "home-mode-"+mode, a.tr(label), pal)
					if strings.EqualFold(snap.Mode, mode) {
						btn.Background(pal.accent.Alpha(.15)).TextColor(pal.accent)
					}
					if btn.Clicked() {
						a.mode(mode)
					}
				}
			} else {
				ui.Text(c, a.tr(cfg.Network)).FontSize(13).TextColor(pal.textMuted)
			}
			ui.Spacer(c)
			if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
				reload := roundAction(c, pal, "home-reload", "redo-dot", a.tr("重载"))
				if a.busy.Get() {
					reload.Disabled(true)
				}
				if reload.Clicked() {
					a.start(false)
				}
			}
			a.launchButton(c, pal)
		})
	})
}

func (a *workspace) launchButton(c *ui.Context, pal *palette) {
	label := a.launchLabel()
	name := "play"
	if label == "停止代理" || label == "断开远端" || label == "取消" {
		name = "square"
	}
	if label == "导入配置" {
		name = "plus"
	}
	btn := ui.ButtonBase(c.Key("launch")).Label(a.tr(label)).Height(52).MinWidth(166).Padding(0, 22).Radius(26).Gap(10).AlignItems(ui.Center)
	btn.Background(pal.accentFill).TextColor(ui.Hex("#ffffff")).Shadow(0, 5, 15, 0, pal.accent.Alpha(.24))
	if btn.Hovered() {
		btn.Background(pal.accentFill.Mix(ui.Hex("#ffffff"), 0.08))
	}
	btn.Children(func() {
		symbol(c, name, 20)
		ui.Text(c, a.tr(label)).FontWeight(700).FontSize(16)
	})
	if btn.Clicked() {
		a.toggle()
	}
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
