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
	"fmt"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/kernels"
	mygoadapter "github.com/YumeYucca/YumeBox/desktop/internal/infra/mygo"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type kernelDownloadState struct {
	id    string
	stage string
	done  int64
	total int64
}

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
	a.run(serviceScope(local), title, func(ctx context.Context) (completion, error) {
		result, err := a.kernels.ChangeService(ctx, action, local)
		return func() {
			a.serviceStatus.Set(result.Status)
			a.serviceChecked = time.Now()
			if result.Stopped != nil {
				a.bind(nil, nil, *result.Stopped, false)
			}
			if result.Uninstalled {
				cfg := a.cfg.Peek()
				cfg.Overrides.Tun = true
				a.cfg.Set(cfg)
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

func (a *workspace) refreshKernels() {
	if a.background.Err() != nil {
		return
	}
	a.workers.Go(func() {
		items := a.kernels.List()
		needsProbeRefresh := false
		for _, item := range items {
			if item.Available && item.Version == "" {
				needsProbeRefresh = true
				break
			}
		}
		if a.background.Err() != nil {
			return
		}
		a.update(func() {
			a.kernelList.Set(items)
			if needsProbeRefresh && !a.kernelProbeScheduled {
				a.kernelProbeScheduled = true
				a.after(450*time.Millisecond, a.refreshKernels)
			}
		})
	})
}

func (a *workspace) selectKernel(id string) {
	if !model.ValidKernel(id) {
		return
	}
	cfg := a.cfg.Peek()
	if cfg.Kernel == id {
		return
	}
	cfg.Kernel = id
	a.settings.networkRestart = true
	a.cfg.Set(cfg)
	a.saveSettingsNow()
}

func (a *workspace) formatKernelProgress(p kernelDownloadState) string {
	stage := a.tr(p.stage)
	if p.stage == "下载中" && p.done > 0 {
		if p.total > 0 {
			pct := min(100, int(p.done*100/p.total))
			return fmt.Sprintf("%s · %s / %s (%d%%)", stage, traffic.FormatBytes(p.done), traffic.FormatBytes(p.total), pct)
		}
		return fmt.Sprintf("%s · %s", stage, traffic.FormatBytes(p.done))
	}
	return stage + "…"
}

func (a *workspace) downloadKernel(id string) {
	name := a.tr(model.KernelName(id))
	a.kernelProgress.Set(kernelDownloadState{id: id, stage: "获取版本信息"})
	a.run(kernelTask, a.tr("下载内核")+" · "+name, func(ctx context.Context) (completion, error) {
		version, err := a.kernels.Download(ctx, id, func(p model.KernelProgress) {
			a.update(func() {
				if ctx.Err() != nil {
					return
				}
				state := kernelDownloadState{id: id, stage: p.Stage, done: p.Done, total: p.Total}
				a.kernelProgress.Set(state)
				a.progress(ctx, name+" · "+a.formatKernelProgress(state))
			})
		})
		if err != nil {
			return func() {
				if a.kernelProgress.Peek().id == id {
					a.kernelProgress.Set(kernelDownloadState{})
				}
			}, err
		}
		return func() {
			if a.kernelProgress.Peek().id == id {
				a.kernelProgress.Set(kernelDownloadState{})
			}
			if ctx.Err() != nil {
				return
			}
			a.kernelProbeScheduled = false
			a.refreshKernels()
			a.probeService()
			if a.cfg.Peek().Kernel == id {
				a.settings.networkRestart = true
				a.saveSettingsNow()
			}
			if a.setWin != nil {
				msg := a.tr("内核已下载")
				if version != "" {
					msg += " · " + version
				}
				a.settings.toast.Set(msg)
			}
		}, nil
	})
}

func (a *workspace) importKernel(id string) {
	dialogTitle := a.tr("导入内核") + " · " + a.tr(model.KernelName(id))
	a.run(kernelTask|dialogTask, "导入内核", func(ctx context.Context) (completion, error) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: dialogTitle})
		if err != nil || len(paths) == 0 {
			return nil, err
		}
		if err := a.kernels.Import(id, paths[0]); err != nil {
			return nil, err
		}
		return func() {
			if ctx.Err() != nil {
				return
			}
			a.kernelProbeScheduled = false
			a.refreshKernels()
			a.probeService()
			if a.cfg.Peek().Kernel == id {
				a.settings.networkRestart = true
				a.saveSettingsNow()
			}
			if a.setWin != nil {
				a.settings.toast.Set(a.tr("内核已导入"))
			}
		}, nil
	})
}

func (a *workspace) removeKernel(id string) {
	if a.cfg.Peek().Kernel == id {
		if a.setWin != nil {
			a.settings.toast.Set(a.tr("请先切换到其他内核后再卸载"))
		}
		return
	}
	if err := a.kernels.Remove(id); err != nil {
		if a.setWin != nil {
			a.settings.toast.Set(a.tr(err.Error()))
		}
		return
	}
	a.kernelProbeScheduled = false
	a.refreshKernels()
	a.probeService()
	if a.setWin != nil {
		a.settings.toast.Set(a.tr("内核已卸载"))
	}
}

func (a *workspace) settingsKernelChooser(pal *palette) {
	if len(a.kernelList.Peek()) == 0 {
		a.after(0, a.refreshKernels)
	}
	switching := ui.NewMemo(a.blocked(runtimeChange | kernelTask | serviceTask))
	switchingRuntime := ui.NewMemo(a.blocked(runtimeChange))

	ui.Dynamic(func() {
		items := a.kernelList.Get()
		byID := make(map[string]model.KernelInfo, len(items))
		installed := make([]string, 0, len(items))
		for _, item := range items {
			byID[item.ID] = item
			if item.Available {
				installed = append(installed, item.ID)
			}
		}
		if len(installed) == 0 {
			installed = []string{model.KernelAlpha}
		}
		active := a.cfg.Get().Kernel
		kernelOptionLabel := func(id string) string {
			item, ok := byID[id]
			if !ok {
				return a.tr(model.KernelName(id))
			}
			label := a.tr(item.Name)
			if !item.Available {
				return label + " · " + a.tr("不可用")
			}
			if item.Bundled {
				if item.Version != "" {
					return label + " (" + a.tr("内置") + " · " + item.Version + ")"
				}
				return label + " (" + a.tr("内置") + ")"
			}
			if item.Version != "" {
				return label + " · " + item.Version
			}
			return label
		}
		detail := ""
		if switchingRuntime.Get() {
			detail = a.tr("正在切换内核…")
		}
		settingsGroup(pal, a.tr("内核版本"), a.tr("内置 Mihomo Alpha 作为默认回退。切换后自动重启运行中的内核。"), func() {
			settingRow(pal, a.tr("当前内核"), detail, func() {
				sig := ui.NewSignal(active)
				watchPreference(sig, func() { a.selectKernel(sig.Peek()) })
				popup("active-kernel", sig, installed, kernelOptionLabel, 260, pal).Disabled(switching.Get)
			})
		})
	})

	ui.Dynamic(func() {
		items := a.kernelList.Get()
		active := a.cfg.Get().Kernel
		settingsGroup(pal, a.tr("内核下载与管理"), a.tr("在线下载 Mihomo 系列内核，或导入自编译版本。"), func() {
			for _, item := range items {
				if item.Bundled {
					continue
				}
				item := item
				a.kernelManageRow(pal, item, active)
			}
		})
	})
}

func (a *workspace) kernelManageRow(pal *palette, item model.KernelInfo, active string) {
	if groupRows > 0 {
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(pal.divider))
	}
	groupRows++
	ui.Column().Key("kernel-row-"+item.ID).Style(s.Padding(11, 0), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(fontPx(82)), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(a.tr(item.Name)).Style(s.FontSize(fontPx(13.5)), s.TextColor(pal.text))
				ui.Dynamic(func() {
					prog := a.kernelProgress.Get()
					var detail string
					if prog.id == item.ID && prog.stage != "" {
						detail = a.formatKernelProgress(prog)
					} else if item.Incompatible {
						detail = a.tr("无法识别为 Mihomo，请选择保留 Go 构建信息的 Mihomo 可执行文件")
					} else if item.Available {
						switch {
						case item.Version != "":
							detail = item.Version + " · " + a.tr("已安装")
						case item.Online:
							detail = a.tr("已安装")
						default:
							detail = a.tr("已导入")
						}
					} else if item.Online {
						detail = a.tr("未安装")
					} else {
						detail = a.tr("仅导入来源可信的 Mihomo 可执行文件")
					}
					ui.Text(detail).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.LineHeight(1.35))
				})
			})
			ui.Dynamic(func() {
				prog := a.kernelProgress.Get()
				downloadingThis := prog.id == item.ID && prog.stage != ""
				ui.Row().Style(s.MaxWidth(s.Fill), s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
					if downloadingThis {
						actionBtn("kernel-cancel-"+item.ID, a.tr("取消"), pal).OnClick(func() {
							if j := a.activeJob(kernelTask); j != nil {
								a.cancelJob(j)
							}
						})
						return
					}
					if item.Online {
						if item.Available {
							actionBtn("kernel-update-"+item.ID, a.tr("更新"), pal).Disabled(a.blocked(kernelTask)).OnClick(func() {
								a.downloadKernel(item.ID)
							})
						} else {
							primaryBtn("kernel-download-"+item.ID, a.tr("下载"), pal).Disabled(a.blocked(kernelTask)).OnClick(func() {
								a.downloadKernel(item.ID)
							})
						}
					} else {
						importLabel := a.tr("导入")
						if item.Available || item.Incompatible {
							importLabel = a.tr("替换")
						}
						actionBtn("kernel-import-"+item.ID, importLabel, pal).Disabled(a.blocked(kernelTask | dialogTask)).OnClick(func() {
							a.importKernel(item.ID)
						})
					}
					if item.Available || item.Incompatible {
						actionBtn("kernel-remove-"+item.ID, a.tr("卸载"), pal).Disabled(func() bool {
							return active == item.ID || a.running(runtimeChange|kernelTask|serviceTask)
						}).OnClick(func() {
							a.removeKernel(item.ID)
						})
					}
				})
			})
		})
		ui.Dynamic(func() {
			prog := a.kernelProgress.Get()
			if prog.id != item.ID || prog.stage == "" {
				return
			}
			pct := float32(0.08)
			switch prog.stage {
			case "下载中":
				if prog.total > 0 {
					pct = min(1, max(0.08, float32(prog.done)/float32(prog.total)))
				} else {
					pct = 0.5
				}
			case "校验并解压内核":
				pct = 1
			}
			ui.Row().Style(s.Width(s.Fill), s.Height(4), s.Radius(2), s.Background(pal.track), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Grow(pct), s.Basis(0), s.Height(s.Fill), s.Radius(2), s.Background(pal.accentFill))
				if pct < 1 {
					ui.Box().Style(s.Grow(1-pct), s.Basis(0), s.Height(s.Fill))
				}
			})
		})
	})
}

func (a *workspace) settingsServicePage(pal *palette) {
	a.settingsKernelChooser(pal)
	serviceJob := ui.NewMemo(func() *job { return findJob(a.jobs.Get(), serviceTask) })
	ui.Dynamic(func() {
		if time.Since(a.serviceChecked) >= serviceProbeInterval && !a.serviceProbing.Peek() && a.activeJob(serviceTask) == nil {
			a.after(0, a.refreshServiceIfStale)
		}
		status := a.serviceStatus.Get()
		settingsGroup(pal, a.tr("内核服务"), a.tr("仅 TUN 需要内核服务。开启 TUN 时会自动安装、启动或修复服务。"), func() {
			if job := serviceJob.Get(); job != nil {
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
	})
}
