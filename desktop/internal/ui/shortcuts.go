// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"strings"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) shortcutPane(pal *palette, cfg model.Settings, node bool) {
	target, iconName, title, color := "配置", "scroll-text", "当前配置", violet
	if node {
		target, iconName, title, color = "代理", "rocket", "当前节点", ocean
	}
	pane := frostedPane(cfg, pal, ui.Column()).Style(s.Grow(1), s.Basis(0), s.Gap(12), s.Padding(16, 17), s.Cursor(s.CursorPointer), s.Hover(s.Background(pal.card)))
	pane.Children(func() {
		paneHeader(iconName, a.tr(title), color)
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
		ui.Text(main).Style(s.SingleLine(true), s.FontWeight(700), s.FontSize(fontPx(18)))
		ui.Spacer()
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
		ui.Text(detail).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.SingleLine(true))
		if !node {
			if p, ok := a.library.Get().Current(); ok && p.Total > 0 && !a.remote.Get() {
				ui.Box().Style(s.Height(5), s.Background(pal.chip), s.Radius(3)).Children(func() {
					fraction := 100 * max(0, min(1, float32(p.Upload+p.Download)/float32(max(1, p.Total))))
					ui.Box().Style(s.Height(5), s.Width(float32(100)), s.Background(pal.chip))
					ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Height(5), s.Width(float32(180*fraction/100)), s.Background(violet), s.Radius(3))
				})
			}
		}
	})
	pane.OnClick(func() {
		a.navigate(target)
	})
}

func (a *workspace) launchBar(pal *palette, cfg model.Settings, narrow bool) {
	frostedPane(cfg, pal, ui.Row()).Style(s.NoShrink(true), s.Padding(12, 14), s.Gap(12), s.Align(s.Center)).Children(func() {
		left := ui.Row().Style(s.Cursor(s.CursorPointer), s.MaxWidth(260), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(40), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Background(pal.accent.Alpha(.12)), s.TextColor(pal.accent)).Children(func() { symbol("settings-2", 19) })
			if !narrow || a.data.Get() == nil {
				ui.Column().Style(s.Gap(3), s.MinWidth(0)).Children(func() {
					mode := a.tr(cfg.Network)
					if a.remote.Get() {
						mode = a.tr("外部控制器")
					} else if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
						mode = a.tr(st.Mode)
					}
					ui.Text(mode).Style(s.FontWeight(700), s.SingleLine(true))
					detail := a.kernelLabel()
					if a.remote.Get() {
						detail = a.connected.Get()
					}
					ui.Text(detail).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.SingleLine(true))
				})
			}
		})
		left.OnClick(func() {
			a.openSettings("网络")
		})
		ui.Spacer()
		if !narrow && a.data.Get() != nil && !a.local.Get().Preview {
			conn := ui.ButtonBase().Key("active-conn").Label(a.tr("活动连接")).Tooltip(a.tr("活动连接")).Style(
				s.Gap(7), s.Padding(0, 10), s.Height(37), s.Radius(12), s.Align(s.Center),
				s.Background(s.Transparent), s.TextColor(pal.text), s.Hover(s.Background(pal.rowHover)),
			)
			conn.Children(func() {
				symbol("link", 15)
				ui.Text(fmt.Sprint(len(a.metrics.Get().Connections))).Style(s.FontWeight(600))
			})
			conn.OnClick(func() {
				a.navigate("连接")
			})
		}
		if snap := a.data.Get(); snap != nil && !a.local.Get().Preview {
			ui.Row().Style(s.Gap(2), s.Radius(15), s.Padding(4), s.Background(pal.chip)).Children(func() {
				for _, mode := range []string{"rule", "global", "direct"} {
					label := map[string]string{"rule": "规则", "global": "全局", "direct": "直连"}[mode]
					btn := ui.ButtonBase().Key("front-mode-"+mode).Label(a.tr(label)).Style(s.Height(34), s.Padding(0, 12), s.Radius(10), s.Align(s.Center))
					active := strings.EqualFold(mode, snap.Mode)
					if active {
						btn.Style(s.Background(pal.card), s.TextColor(pal.accent))
					} else {
						btn.Style(s.Background(s.Transparent), s.TextColor(pal.text))
						mode := mode
						btn.OnClick(func() { a.mode(mode) })
					}
					btn.Disabled(a.busy)
					btn.Children(func() { ui.Text(a.tr(label)).Style(s.FontSize(fontPx(13)), s.FontWeight(500)) })
				}
			})
		}
		if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
			reload := roundAction(pal, "launch-reload", "redo-dot", a.tr("重载")).Disabled(a.busy)
			reload.OnClick(func() {
				a.start(false)
			})
		}
		a.launchButton(pal)
	})
}

func (a *workspace) sectionHeading(pal *palette, icon, title string, color s.Color) {
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Box().Style(s.Width(26), s.Height(26), s.Radius(7), s.Background(color.Alpha(.12)), s.TextColor(color), s.Align(s.Center), s.Justify(s.Center)).Children(func() { symbol(icon, 15) })
		ui.Text(a.tr(title)).Style(s.FontSize(fontPx(14)), s.FontWeight(650), s.TextColor(pal.text))
	})
}
