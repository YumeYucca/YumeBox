//go:build !js

package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/appupdate"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type appUpdates struct {
	*workspace
	build      appupdate.Build
	state      *Signal[updateState]
	cancel     context.CancelFunc
	generation int
}

type updateState struct {
	release                         *appupdate.Release
	status                          string
	checking, installing, installed bool
	percent                         int
}

func (a *workspace) startUpdates(build appupdate.Build) {
	if build.UpdateChannel != appupdate.Stable && build.UpdateChannel != appupdate.Nightly {
		return
	}
	u := &appUpdates{workspace: a, build: build, state: NewSignal(updateState{})}
	a.updateAvailable = NewSignal("")
	a.updateSettings = u.settingsPage
	u.schedule(10 * time.Second)
}

func (u *appUpdates) schedule(delay time.Duration) {
	u.after(delay, func() {
		if u.cfg.Peek().AutoCheckUpdate && !u.state.Peek().checking {
			u.check(true)
		}
		u.schedule(24 * time.Hour)
	})
}

func (u *appUpdates) reset() {
	u.generation++
	if u.cancel != nil {
		u.cancel()
		u.cancel = nil
	}
	u.updateAvailable.Set("")
	u.state.Set(updateState{})
}

func (u *appUpdates) check(background bool) {
	if current := u.state.Peek(); current.installing || current.installed {
		return
	}
	u.reset()
	channel := u.build.Channel(u.cfg.Peek().UpdateChannel)
	gen := u.generation
	ctx, cancel := context.WithCancel(u.background)
	u.cancel = cancel
	u.state.Set(updateState{checking: true, status: "正在检查更新"})
	u.workers.Go(func() {
		defer cancel()
		r, err := u.build.Check(ctx, channel)
		u.update(func() {
			if gen != u.generation {
				return
			}
			u.cancel = nil
			switch {
			case err != nil:
				log.Printf("check desktop update (%s): %v", channel, err)
				u.state.Set(updateState{status: "检查更新失败"})
			case r == nil:
				u.state.Set(updateState{status: "已是最新版本"})
			default:
				u.state.Set(updateState{release: r, status: "发现新版本"})
				if background {
					u.updateAvailable.Set(r.VersionName)
				}
			}
		})
	})
}

func (u *appUpdates) install() {
	state := u.state.Peek()
	r := state.release
	if r == nil || r.Update == nil || state.installing || state.installed {
		return
	}
	ctx, cancel := context.WithTimeout(u.background, 15*time.Minute)
	u.cancel = cancel
	u.updateAvailable.Set("")
	u.state.Set(updateState{release: r, installing: true, status: "下载中"})
	u.workers.Go(func() {
		defer cancel()
		last := -1
		err := r.Update.Install(ctx, func(done, total int64) {
			percent := int(done * 100 / total)
			if percent != last {
				last = percent
				u.update(func() {
					if st := u.state.Peek(); st.installing && st.release == r {
						st.percent = percent
						u.state.Set(st)
					}
				})
			}
		})
		u.update(func() {
			u.cancel = nil
			switch {
			case err == nil:
				u.state.Set(updateState{release: r, installed: true, status: "重启后生效"})
			case errors.Is(err, appupdate.ErrRetired):
				u.state.Set(updateState{})
				u.check(false)
			case errors.Is(err, context.Canceled):
				u.state.Set(state)
			default:
				log.Printf("install desktop update: %v", err)
				u.state.Set(updateState{release: r, status: "安装更新失败"})
			}
		})
	})
}

func (u *appUpdates) settingsPage(pal *palette) {
	cfg := u.cfg.Peek()
	channel := NewSignal(u.build.Channel(cfg.UpdateChannel))
	watchPreference(channel, func() {
		next := u.cfg.Peek()
		next.UpdateChannel = channel.Peek()
		u.cfg.Set(next)
		u.scheduleSettingsSave()
		u.check(false)
	})
	locked := func() bool { st := u.state.Get(); return st.installing || st.installed }
	settingsGroup(pal, "", "", func() {
		label := u.tr("自动检查更新")
		settingRow(pal, label, "", func() {
			u.switchControl("auto-check-update", cfg.AutoCheckUpdate, label, func(on bool) {
				next := u.cfg.Peek()
				next.AutoCheckUpdate = on
				u.cfg.Set(next)
				u.scheduleSettingsSave()
				if on {
					u.check(false)
				} else {
					u.reset()
				}
			}).Disabled(locked)
		})
		settingRow(pal, u.tr("更新通道"), "", func() {
			ui.Dynamic(func() {
				ids := []string{appupdate.Stable, appupdate.Nightly}
				labels := []string{u.tr("稳定版"), "Nightly"}
				if locked() {
					ui.Text(labels[slicesIndex(ids, channel.Get())]).Style(s.TextColor(pal.textMuted))
					return
				}
				u.segmented("update-channel", channel, ids, labels)
			})
		})
		ui.Dynamic(func() {
			st := u.state.Get()
			status := u.tr(st.status)
			if st.installing {
				status += fmt.Sprintf(" · %d%%", st.percent)
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(12, 0)).Children(func() {
				ui.Text(status).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
				switch {
				case st.installed:
					primaryBtn("restart-update", u.tr("重启应用"), pal).OnClick(func() { mygo.App.Relaunch("--updated") })
				case st.installing:
					actionBtn("cancel-update", u.tr("取消"), pal).OnClick(func() {
						if u.cancel != nil {
							u.cancel()
						}
					})
				default:
					actionBtn("check-update", u.tr("检查更新"), pal).Disabled(st.checking).OnClick(func() { u.check(false) })
					if st.release != nil && st.release.Update != nil {
						primaryBtn("install-update", u.tr("安装更新"), pal).OnClick(u.install)
					} else if st.release != nil || st.status == "检查更新失败" {
						actionBtn("download-update", u.tr("前往下载"), pal).OnClick(func() {
							if err := mygo.Shell.OpenExternal("https://yumebox.yumeyuka.moe/download?channel=" + channel.Peek()); err != nil {
								ui.Current().Toast(err.Error())
							}
						})
					}
				}
			})
			if r := st.release; r != nil {
				ui.Text(fmt.Sprintf("%s · %s (%d)", u.tr("更新日志"), r.VersionName, r.VersionCode)).Selectable().Style(s.FontSize(fontPx(14)), s.FontWeight(600), s.TextColor(pal.text))
				ui.Text(r.Notes).Selectable().Style(s.FontSize(fontPx(13)), s.LineHeight(1.5), s.TextColor(pal.textMuted), s.Padding(8, 0, 14, 0), s.MaxWidth(s.Fill))
			}
		})
	})
}
