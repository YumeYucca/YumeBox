// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/backup"
	"github.com/YumeYucca/YumeBox-Desktop/internal/kernel"
	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/resources"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func builtinOverrides() backup.Builtins {
	result := backup.Builtins{}
	files, _ := resources.Files.ReadDir("builtin")
	for _, file := range files {
		ext := filepath.Ext(file.Name())
		name := strings.TrimSuffix(file.Name(), ext)
		id := "builtin-" + strings.ReplaceAll(name, "_", "-")
		data, err := resources.Files.ReadFile("builtin/" + file.Name())
		if err != nil {
			continue
		}
		result[id] = profile.Override{ID: id, Name: name, Ext: strings.TrimPrefix(ext, "."), Text: string(data)}
	}
	return result
}

func (a *workspace) portable() backup.Bundle {
	return backup.Capture(*a.library.Peek(), a.preferences(), *a.backends.Peek(), *a.wifi.Peek())
}

func (a *workspace) exportProfiles(desktop bool) {
	if a.sub.Running() {
		a.problem.Set("请先停止 Sub-Store 以导出一致的业务数据")
		return
	}
	data := a.portable()
	if desktop {
		data.WithDesktop(a.preferences(), a.subConfig)
	}
	wall := a.cfg.Peek().Wallpaper
	a.run("导出配置", func(ctx context.Context) (completion, error) {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: "导出明文备份", DefaultPath: "YumeBox-" + time.Now().Format(time.DateOnly) + ".zip", Filters: []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}}})
		if err != nil || path == "" {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !strings.EqualFold(filepath.Ext(path), ".zip") {
			path += ".zip"
		}
		if err = data.LoadWallpaper(wall); err != nil {
			return nil, err
		}
		if err := data.LoadSubData(a.sub.Root); err != nil {
			return nil, err
		}
		if err = backup.ExportBundle(path, data); err != nil {
			return nil, err
		}
		return func() { a.notice.Set("已导出 " + filepath.Base(path)) }, nil
	})
}

func (a *workspace) backupCard() {
	pending := ui.NewSignal[*backup.Bundle](nil)
	ui.Column().Style(card).Children(func() {
		ui.Text(a.tr("备份与恢复 · Android v1")).Style(sectionTitle)
		ui.Text(a.tr("ZIP 含明文订阅、节点、壁纸、Wi-Fi 名称、后端地址和 Sub-Store 数据，可能包含访问密钥。请妥善保管。")).Style(muted)
		ui.Row().Style(row, s.Wrap(true)).Children(func() {
			action(a.tr("导出 Android v1"), func() { a.exportProfiles(false) }).Disabled(a.busy)
			action(a.tr("导出桌面备份"), func() { a.exportProfiles(true) }).Disabled(a.busy)
			action(a.tr("读取备份"), func() {
				a.pick("选择 Android v1 备份", func(path string) {
					pending.Set(nil)
					a.run("检查备份", func(ctx context.Context) (completion, error) {
						lib, err := backup.ReadBundle(path, builtinOverrides())
						if err != nil {
							return nil, err
						}
						if ctx.Err() != nil {
							return nil, ctx.Err()
						}
						return func() { pending.Set(&lib) }, nil
					})
				})
			}).Disabled(a.busy)
			action(a.tr("读取恢复前快照"), func() {
				a.run("读取快照", func(context.Context) (completion, error) {
					var lib backup.Bundle
					if err := a.db.Load("before-restore", &lib); err != nil {
						return nil, err
					}
					if len(lib.Profiles) == 0 && lib.Appearance == nil {
						return nil, errors.New("暂无恢复前快照")
					}
					return func() { pending.Set(&lib) }, lib.Validate()
				})
			}).Disabled(a.busy)
		})
		ui.DynamicOn(pending.Get, func(incoming *backup.Bundle) {
			if incoming == nil {
				return
			}
			ui.DynamicOn(a.library.Get, func(local *profile.Library) {
				merged := backup.Merge(*local, incoming.Library)
				added := len(merged.Profiles) - len(local.Profiles)
				ui.Text(fmt.Sprintf("本机 %d 份，备份 %d 份，新增 %d 份，重复 %d 份", len(local.Profiles), len(incoming.Profiles), added, len(incoming.Profiles)-added))
				if incoming.SubData != nil {
					ui.Text(fmt.Sprintf("Sub-Store · %d 个文件", len(incoming.SubData))).Style(muted)
				}
				if incoming.Desktop != nil {
					ui.Text("桌面设置含网络、应用分流、启动行为及 Sub-Store 端口，覆盖前请确认备份来源").Style(muted)
				}
				if app := incoming.Appearance; app != nil {
					ui.Text(fmt.Sprintf("外观 · %s  #%06X  · 文案与作者 · 自定义壁纸 %s", incoming.Settings(a.cfg.Peek()).Theme, app.Color&0xffffff, formatBytes(int64(len(incoming.Wallpaper))))).Style(muted)
				}
				if incoming.Backends != nil {
					ui.Text(fmt.Sprintf("外部控制器 %d 个 · 恢复后手动连接", len(*incoming.Backends))).Style(muted)
				}
				if incoming.Wifi != nil {
					ui.Text(fmt.Sprintf("Wi-Fi 规则 %d 条 · 请核对后启用", len(incoming.Wifi.Rules))).Style(muted)
				}
				for _, p := range incoming.Profiles[:min(8, len(incoming.Profiles))] {
					ui.Text(fmt.Sprintf("%s · %d 条覆写", p.Name, len(p.Overrides))).Style(muted)
				}
				ui.Text(a.tr("请确认来源可信。恢复将校验并执行覆写，保存恢复前快照，停止本机内核。合并保留本机外观及同 ID 项，覆盖替换备份所含类别。加密配置在输入密钥后校验。")).Style(muted)
				ui.Row().Style(row, s.Wrap(true)).Children(func() {
					primary(a.tr("合并新增项"), func() { a.restore(*incoming, true) }).Disabled(a.busy)
					action(a.tr("覆盖恢复"), func() { a.restore(*incoming, false) }).Disabled(a.busy)
					action(a.tr("取消"), func() { pending.Set(nil) })
				})
			})
		})
	})
}

func (a *workspace) restore(incoming backup.Bundle, merge bool) {
	if a.remote.Peek() {
		a.problem.Set("请先断开远程控制器")
		return
	}
	if a.form.Peek() != nil {
		a.problem.Set("请先保存或关闭编辑中的配置")
		return
	}
	prev := a.library.Peek()
	cfg := a.preferences()
	previous := a.portable()
	previous.WithDesktop(cfg, a.subConfig)
	picture := a.picture.Peek()
	state := a.local.Peek()
	old, _ := prev.Current()
	oldKey := a.keys[old.ID]
	a.run("校验并恢复配置库", func(ctx context.Context) (completion, error) {
		if err := previous.LoadWallpaper(cfg.Wallpaper); err != nil {
			return nil, fmt.Errorf("保存旧壁纸快照失败 · %w", err)
		}
		a.sub.Stop()
		if err := previous.LoadSubData(a.sub.Root); err != nil {
			return nil, err
		}
		if merge {
			incoming = incoming.MergeWith(previous)
		}
		next := incoming.Library
		settings := incoming.Settings(cfg)
		fallback := ""
		if _, err := kernel.Resolve(a.db.Root, a.core.Assets, settings.Kernel); err != nil {
			settings.Kernel = ""
			fallback += " · 已回退至内置内核"
		}
		if settings.Network == platform.Tun && !a.tunAvailable(settings.Kernel) {
			settings.Network = platform.CoreOnly
			fallback += " · 当前环境改用仅运行内核"
		}
		service := previous.Desktop.Service
		if incoming.Desktop != nil {
			service = incoming.Desktop.Service
		}
		list := previous.Backends
		if incoming.Backends != nil {
			list = incoming.Backends
		}
		policy := previous.Wifi
		if incoming.Wifi != nil {
			policy = incoming.Wifi
		}
		if err := policy.Validate(); err != nil {
			return nil, err
		}
		if incoming.Appearance != nil {
			picture = sky
			if settings.Source == "moe" {
				picture = wallpaper
			}
		}
		if len(incoming.Wallpaper) > 0 {
			path, err := backup.SaveWallpaper(a.db.Root, incoming.Wallpaper)
			if err != nil {
				return nil, err
			}
			pic, err := decodeArt(incoming.Wallpaper)
			if err != nil {
				return nil, err
			}
			settings.Wallpaper = path
			settings.Source = "file"
			picture = pic
		}
		if err := next.Validate(); err != nil {
			return nil, err
		}
		for _, p := range next.Profiles {
			if _, exists := prev.Find(p.ID); merge && exists {
				continue
			}
			if !p.Encrypted() {
				if _, err := a.core.Verify(ctx, p, "", settings); err != nil {
					return nil, fmt.Errorf("%s · %w", p.Name, err)
				}
			}
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err := a.core.Stop(); err != nil {
			st := a.core.Snapshot()
			return func() { a.bind(nil, nil, st, false) }, err
		}
		if err := incoming.RestoreSubData(a.sub.Root, func() error { return a.db.Restore(ctx, previous, next, settings, list, policy, service) }); err != nil {
			if state.Phase == engine.Running {
				undo, e := a.launch(a.background, old, oldKey, cfg, state.Preview)
				return undo, errors.Join(err, e)
			}
			return nil, err
		}
		st := a.core.Snapshot()
		return func() {
			a.bind(nil, nil, st, false)
			if !merge {
				clear(a.keys)
			}
			a.restartAt = time.Time{}
			clear(a.nextCheck)
			a.subConfig = service
			a.subRunning.Set(false)
			a.cfg.Set(settings)
			a.picture.Set(picture)
			a.theme(settings)
			a.order.Set(settings.Order)
			a.layout.Set(settings.Layout)
			a.collapsed.Set(settings.Collapsed)
			a.backends.Set(list)
			a.wifi.Set(policy)
			a.resetWatch()
			a.library.Set(&next)
			a.navigate("配置")
			a.notice.Set("配置库已恢复，请确认当前配置后启动" + fallback)
		}, nil
	})
}
