// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"strings"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) shortcutPane(c *ui.Context, pal *palette, cfg model.Settings, node bool) {
	target, iconName, title, color := "配置", "scroll-text", "当前配置", violet
	if node {
		target, iconName, title, color = "代理", "rocket", "当前节点", ocean
	}
	pane := frostedPane(c, cfg, pal, ui.Column(c)).Grow(1).Basis(0).Gap(12).Padding(16, 17).Cursor(ui.CursorPointer)
	if pane.Hovered() {
		pane.Background(pal.card)
	}
	pane.Children(func() {
		paneHeader(c, iconName, a.tr(title), color)
		main := a.tr("选择节点")
		if node {
			if snap := a.data.Get(); snap != nil {
				if name := snap.Proxies[a.group.Get()].Now; name != "" {
					main = name
				}
			}
		} else if a.remote.Get() {
			main = a.tr("外部控制器")
		} else if p, ok := a.library.Get().Current(); ok {
			main = p.Name
		}
		ui.Text(c, main).SingleLine().FontWeight(700).FontSize(18)
		ui.Spacer(c)
		detail := a.tr("停止时可预览")
		if node {
			if snap := a.data.Get(); snap != nil {
				detail = a.group.Get() + "  ·  " + fmt.Sprint(len(snap.Proxies[a.group.Get()].All)) + " " + a.tr("节点")
			}
		} else if a.remote.Get() {
			detail = a.connected.Get()
		} else if p, ok := a.library.Get().Current(); ok {
			switch {
			case p.Total > 0:
				detail = a.tr("剩余") + "  " + formatBytes(max(0, p.Total-p.Upload-p.Download))
			case p.Expire > 0:
				detail = time.UnixMilli(p.Expire).Format("2006.01.02") + "  " + a.tr("到期")
			case p.Remote():
				detail = a.tr("订阅")
			default:
				detail = a.tr("本地文件")
			}
		} else {
			detail = a.tr("添加订阅")
		}
		ui.Text(c, detail).FontSize(13).TextColor(pal.textMuted).SingleLine()
		if !node {
			if p, ok := a.library.Get().Current(); ok && p.Total > 0 && !a.remote.Get() {
				ui.Box(c).Height(5).Background(pal.chip).Radius(3).Children(func() {
					fraction := 100 * max(0, min(1, float32(p.Upload+p.Download)/float32(max(1, p.Total))))
					ui.Box(c).Height(5).Width(float32(100)).Background(pal.chip)
					ui.Box(c).Absolute().Left(0).Top(0).Height(5).Width(float32(180 * fraction / 100)).Background(violet).Radius(3)
				})
			}
		}
	})
	if pane.Clicked() {
		a.navigate(target)
	}
}

func (a *workspace) launchBar(c *ui.Context, pal *palette, cfg model.Settings, narrow bool) {
	frostedPane(c, cfg, pal, ui.Row(c)).Shrink(0).Padding(12, 14).Gap(12).AlignItems(ui.Center).Children(func() {
		left := ui.Row(c).Cursor(ui.CursorPointer).MaxWidth(260).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Box(c).Size(40, 40).Radius(14).Center().Background(pal.accent.Alpha(.12)).TextColor(pal.accent).Children(func() { symbol(c, "settings-2", 19) })
			if !narrow || a.data.Get() == nil {
				ui.Column(c).Gap(3).MinWidth(0).Children(func() {
					mode := a.tr(cfg.Network)
					if a.remote.Get() {
						mode = a.tr("外部控制器")
					} else if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
						mode = a.tr(st.Mode)
					}
					ui.Text(c, mode).FontWeight(700).SingleLine()
					detail := a.kernelLabel()
					if a.remote.Get() {
						detail = a.connected.Get()
					}
					ui.Text(c, detail).FontSize(12).TextColor(pal.textMuted).SingleLine()
				})
			}
		})
		if left.Clicked() {
			a.openSettings("网络与运行")
		}
		ui.Spacer(c)
		if !narrow && a.data.Get() != nil && !a.local.Get().Preview {
			conn := ui.ButtonBase(c.Key("active-conn")).Label(a.tr("活动连接")).Tooltip(a.tr("活动连接")).Gap(7).Padding(0, 10).Height(37).Radius(12).AlignItems(ui.Center)
			conn.Background(ui.Transparent).TextColor(pal.text)
			if conn.Hovered() {
				conn.Background(pal.rowHover)
			}
			conn.Children(func() {
				symbol(c, "link", 15)
				ui.Text(c, fmt.Sprint(len(a.metrics.Get().Connections))).FontWeight(600)
			})
			if conn.Clicked() {
				a.navigate("连接")
			}
		}
		if snap := a.data.Get(); snap != nil && !a.local.Get().Preview {
			ui.Row(c).Gap(2).Radius(15).Padding(4).Background(pal.chip).Children(func() {
				for _, mode := range []string{"rule", "global", "direct"} {
					label := map[string]string{"rule": "规则", "global": "全局", "direct": "直连"}[mode]
					btn := ui.ButtonBase(c.Key("front-mode-"+mode)).Label(a.tr(label)).Height(34).Padding(0, 12).Radius(10).AlignItems(ui.Center)
					btn.Background(ui.Transparent).TextColor(pal.text)
					if strings.EqualFold(mode, snap.Mode) {
						btn.Background(pal.card).TextColor(pal.accent)
					}
					if a.busy.Get() {
						btn.Disabled(true)
					}
					btn.Children(func() { ui.Text(c, a.tr(label)).FontSize(13).FontWeight(500) })
					if btn.Clicked() && !strings.EqualFold(mode, snap.Mode) {
						a.mode(mode)
					}
				}
			})
		}
		if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
			reload := roundAction(c, pal, "launch-reload", "redo-dot", a.tr("重载"))
			if a.busy.Get() {
				reload.Disabled(true)
			}
			if reload.Clicked() {
				a.start(false)
			}
		}
		a.launchButton(c, pal)
	})
}

func (a *workspace) emptyView(c *ui.Context, pal *palette, icon, title string) {
	ui.Column(c).Padding(24, 10).Gap(10).AlignItems(ui.Center).Background(pal.chip).Radius(12).Children(func() {
		ui.Box(c).Size(40, 40).Radius(10).Background(pal.accent.Alpha(.1)).Center().TextColor(pal.accent).Children(func() { symbol(c, icon, 20) })
		ui.Text(c, title).FontSize(13).TextColor(pal.textMuted)
	})
}

func (a *workspace) sectionHeading(c *ui.Context, pal *palette, icon, title string, color ui.Color) {
	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Box(c).Size(26, 26).Radius(7).Background(color.Alpha(.12)).TextColor(color).Center().Children(func() { symbol(c, icon, 15) })
		ui.Text(c, a.tr(title)).FontSize(14).FontWeight(650).TextColor(pal.text)
	})
}
