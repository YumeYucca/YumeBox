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
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/kernels"
	mygoadapter "github.com/YumeYucca/YumeBox/desktop/internal/infra/mygo"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

const serviceProbeInterval = 5 * time.Second

func (a *workspace) probeService() {
	if a.serviceProbing.Peek() || a.activeJob(serviceTask) != nil || a.background.Err() != nil {
		return
	}
	a.serviceProbing.Set(true)
	checked := a.serviceChecked
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		status := a.kernels.Status()
		a.update(func() {
			a.serviceProbing.Set(false)
			if a.serviceChecked != checked || a.activeJob(serviceTask) != nil {
				return
			}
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

func (a *workspace) serviceStatusText(status model.ServiceStatus) string {
	switch {
	case !status.Supported:
		return "当前平台不支持内核服务"
	case status.NeedsRepair:
		return "内核服务需要修复"
	case status.Ready():
		return "运行中"
	case status.Installed:
		return "已停止"
	default:
		return "内核服务未安装"
	}
}

func serviceScope(local model.State) taskScope {
	scope := runtimeTask | serviceTask
	if kernels.Managed(local) {
		scope |= libraryTask // relaunch reads the selected profile
	}
	return scope
}

func (a *workspace) serviceBlocked() bool {
	return a.running(serviceScope(a.local.Get()))
}

func (a *workspace) runServiceAction(action kernels.ServiceAction, title, toast string) {
	local := a.local.Peek()
	a.run(serviceScope(local), a.tr(title), func(ctx context.Context) (completion, error) {
		result, err := a.kernels.ChangeService(ctx, action, local)
		return func() {
			a.serviceStatus.Set(result.Status)
			a.serviceChecked = time.Now()
			if result.Stopped != nil {
				a.bind(nil, nil, *result.Stopped, false)
			}
			if result.Uninstalled {
				a.lastNetwork = model.WithoutTun(a.lastNetwork)
				if mode := a.cfg.Peek().Network; model.UsesTun(mode) {
					a.restartAt = time.Time{}
					a.setNetworkMode(model.WithoutTun(mode))
				}
				if a.resume != nil {
					a.resume.network = model.WithoutTun(a.resume.network)
				}
			}
			if result.Stopped != nil && err == nil && !a.stopPending && ctx.Err() == nil {
				a.launchCurrent()
			}
			if err == nil {
				a.settings.toast.Set(a.tr(toast))
			}
		}, err
	})
}

func (a *workspace) confirmServiceUninstall() {
	a.settings.confirm = &confirmation{
		open: true, title: a.tr("卸载内核服务？"), detail: a.tr("卸载会停止服务托管的内核，并关闭 TUN。"),
		action: a.tr("卸载"),
		run: func() {
			a.runServiceAction(kernels.Uninstall, "正在卸载内核服务", "内核服务已卸载")
		},
	}
	a.invalidate()
}

func (a *workspace) serviceControls(pal *palette, status model.ServiceStatus) {
	switch {
	case !status.Installed:
		primaryBtn("service-install", a.tr("安装内核服务"), pal).Disabled(a.serviceBlocked).OnClick(func() {
			a.runServiceAction(kernels.Install, "正在请求管理员权限以安装内核服务", "内核服务已安装")
		})
		return
	case status.NeedsRepair:
		primaryBtn("service-repair", a.tr("修复内核服务"), pal).Disabled(a.serviceBlocked).OnClick(func() {
			a.runServiceAction(kernels.Install, "正在请求管理员权限以修复内核服务", "内核服务已修复")
		})
	case status.Ready():
		actionBtn("service-restart", a.tr("重启内核服务"), pal).Disabled(a.serviceBlocked).OnClick(func() {
			a.runServiceAction(kernels.Restart, "正在重启内核服务", "内核服务已重启")
		})
	default:
		primaryBtn("service-start", a.tr("启动内核服务"), pal).Disabled(a.serviceBlocked).OnClick(func() {
			a.runServiceAction(kernels.Restart, "正在启动内核服务", "运行中")
		})
	}
	actionBtn("service-uninstall", a.tr("卸载内核服务"), pal).
		Disabled(a.serviceBlocked).OnClick(a.confirmServiceUninstall)
}

func (a *workspace) settingsServicePage(pal *palette) {
	if time.Since(a.serviceChecked) >= serviceProbeInterval && !a.serviceProbing.Peek() && a.activeJob(serviceTask) == nil {
		a.after(0, a.refreshServiceIfStale)
	}
	status := a.serviceStatus.Get()
	settingsGroup(pal, a.tr("内核服务"), a.tr("仅 TUN 需要内核服务。开启 TUN 时会自动安装、启动或修复服务。"), func() {
		if job := findJob(a.jobs.Get(), serviceTask); job != nil {
			message := job.progress.Get()
			if message == "" {
				message = job.title
			}
			settingRow(pal, a.tr(message), "", nil)
			return
		}
		if a.serviceChecked.IsZero() && a.serviceProbing.Get() {
			settingRow(pal, a.tr("正在验证内核服务"), "", nil)
			return
		}
		detail := status.Detail
		if detail == a.serviceStatusText(status) {
			detail = ""
		}
		if detail != "" {
			detail = a.tr(detail)
		} else if status.Ready() {
			// A successful probe verifies the service bundle matches this app.
			detail = mygoadapter.BuildLabel()
		}
		var control func()
		if status.Supported {
			control = func() { a.serviceControls(pal, status) }
		}
		settingRow(pal, a.tr(a.serviceStatusText(status)), detail, control)
	})
}
