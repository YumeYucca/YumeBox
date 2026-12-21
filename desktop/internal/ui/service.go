// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

const serviceProbeInterval = 5 * time.Second

// probeService refreshes the cached service status off the UI thread.
func (a *workspace) probeService() {
	if a.serviceProbing || a.background.Err() != nil {
		return
	}
	a.serviceProbing = true
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		status := a.serviceSvc.Status()
		a.update(func() {
			a.serviceProbing = false
			a.serviceChecked = time.Now()
			a.serviceStatus.Set(status)
		})
	}()
}

func (a *workspace) refreshServiceIfStale() {
	if time.Since(a.serviceChecked) >= serviceProbeInterval {
		a.probeService()
	}
}

// ensureServiceForTun installs or restarts the privileged service through the
// platform elevation prompt before a TUN launch. Non-TUN modes keep running as
// the current user and never trigger elevation.
func (a *workspace) ensureServiceForTun(ctx context.Context) error {
	status := a.serviceSvc.Status()
	if !status.Supported || status.Ready() {
		return nil
	}
	var err error
	if status.Installed {
		err = a.serviceSvc.Restart(ctx)
	} else {
		err = a.serviceSvc.Install(ctx)
	}
	if err != nil {
		return err
	}
	fresh := a.serviceSvc.Status()
	if !fresh.Ready() {
		return errors.New("内核服务启动后未就绪")
	}
	a.update(func() {
		a.serviceStatus.Set(fresh)
		a.serviceChecked = time.Now()
	})
	return nil
}

func (a *workspace) serviceStatusText(status model.ServiceStatus) string {
	switch {
	case !status.Supported:
		return "当前平台不支持内核服务"
	case status.Running:
		return "运行中"
	case status.Installed:
		return "已停止"
	default:
		return "内核服务未安装"
	}
}

func (a *workspace) runServiceAction(title, toast string, action func(context.Context) error) {
	a.run(title, func(ctx context.Context) (completion, error) {
		if err := action(ctx); err != nil {
			return nil, err
		}
		status := a.serviceSvc.Status()
		return func() {
			a.serviceStatus.Set(status)
			a.serviceChecked = time.Now()
			if toast != "" {
				a.settings.toast = a.tr(toast)
			}
			if a.setWin != nil {
				a.invalidate()
			}
		}, nil
	})
}

func (a *workspace) uninstallService() {
	a.runServiceAction(a.tr("正在卸载内核服务"), "内核服务已卸载", func(ctx context.Context) error {
		local := a.local.Peek()
		if local.Phase == engine.Running && local.Mode == model.Tun {
			if err := a.core.Stop(); err != nil {
				return err
			}
			state := a.core.Snapshot()
			a.update(func() { a.bind(nil, nil, state, false) })
		}
		return a.serviceSvc.Uninstall(ctx)
	})
}

func (a *workspace) confirmServiceUninstall() {
	a.settings.confirm = &confirmation{
		open: true, title: a.tr("卸载内核服务？"), detail: a.tr("卸载后 TUN 模式将无法通过系统服务运行。"),
		action: a.tr("卸载"),
		run:    a.uninstallService,
	}
	a.invalidate()
}

func (a *workspace) settingsServicePage(pal *palette) {
	a.refreshServiceIfStale()
	status := a.serviceStatus.Get()
	current := a.cfg.Get().Kernel
	settingsGroup(pal, a.tr("内核"), "", func() {
		for _, branch := range model.KernelBranches() {
			branch := branch
			label := a.kernels.Label(branch)
			if branch == current {
				settingRow(pal, label, "", func() {
					ui.Row(appCtx).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Icon(appCtx, symbols["check"]).FontSize(15).TextColor(pal.accent)
						ui.Text(appCtx, a.tr("当前")).FontSize(fontPx(12.5)).TextColor(pal.textMuted)
					})
				})
				continue
			}
			settingRow(pal, label, "", func() {
				b := actionBtn("kernel-"+branch, a.tr("切换"), pal).Disabled(a.busy.Get() || a.remote.Get())
				if b.Clicked() {
					a.confirmSwitchKernel(branch)
				}
			})
		}
	})
	ui.Column(appCtx).Gap(8).Children(func() {
		display.Text(appCtx, a.tr("切换内核时会校验当前配置，运行中会自动重启内核。远程控制器连接时无法切换本地内核。"), display.TextProps{
			Type: display.TextSecondary, FontSize: fontPx(12.5),
		})
	})
	settingsGroup(pal, a.tr("内核服务"), "", func() {
		detail := status.Detail
		if detail != "" {
			detail = a.tr(detail)
		}
		settingRow(pal, a.tr(a.serviceStatusText(status)), detail, func() {
			if !status.Supported {
				return
			}
			if status.Installed {
				var restart ui.Element
				if status.Running {
					restart = actionBtn("service-restart", a.tr("重启内核服务"), pal)
				} else {
					restart = primaryBtn("service-start", a.tr("重启内核服务"), pal)
				}
				restart = restart.Disabled(a.busy.Get())
				if restart.Clicked() {
					title := "正在重启内核服务"
					if !status.Running {
						title = "正在启动内核服务"
					}
					a.runServiceAction(a.tr(title), "内核服务已重启", a.serviceSvc.Restart)
				}
				remove := actionBtn("service-uninstall", a.tr("卸载内核服务"), pal).Disabled(a.busy.Get())
				if remove.Clicked() {
					a.confirmServiceUninstall()
				}
				return
			}
			install := primaryBtn("service-install", a.tr("安装内核服务"), pal).Disabled(a.busy.Get())
			if install.Clicked() {
				a.runServiceAction(a.tr("正在安装内核服务"), "内核服务已安装", a.serviceSvc.Install)
			}
		})
		settingRow(pal, a.tr("刷新状态"), "", func() {
			refresh := actionBtn("service-refresh", a.tr("刷新状态"), pal).Disabled(a.busy.Get() || a.serviceProbing)
			if refresh.Clicked() {
				a.probeService()
			}
		})
	})
	ui.Column(appCtx).Gap(8).Children(func() {
		display.Text(appCtx, a.tr("通过系统服务以管理员权限托管内核。TUN 模式自动通过内核服务运行，其他模式仍使用当前用户进程。"), display.TextProps{
			Type: display.TextSecondary, FontSize: fontPx(12.5),
		})
		display.Text(appCtx, a.tr("安装、重启和卸载时会请求系统管理员授权。"), display.TextProps{
			Type: display.TextSecondary, FontSize: fontPx(12.5),
		})
	})
}
