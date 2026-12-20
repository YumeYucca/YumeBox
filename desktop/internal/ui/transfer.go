// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/backup"
	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"
	"github.com/YumeYucca/YumeBox/resources"

	"github.com/egoist/mygo"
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
	return backup.Capture(*a.library.Peek(), a.preferences(), *a.backends.Peek())
}

func (a *workspace) exportProfiles(desktop bool) {
	data := a.portable()
	if desktop {
		data.WithDesktop(a.preferences())
	}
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
		if err = backup.ExportBundle(path, data); err != nil {
			return nil, err
		}
		return func() {
			a.settings.toast = "已导出 " + filepath.Base(path)
			a.invalidate()
		}, nil
	})
}

func (a *workspace) backupPage(pal *palette) {
	settingsGroup(pal, "", a.tr("ZIP 含明文凭据"), func() {
		settingRow(pal, "Android v1", "", func() {
			b := actionBtn("export-android", a.tr("导出"), pal).Disabled(a.busy)
			b.OnClick(func() {
				a.exportProfiles(false)
			})
		})
		settingRow(pal, a.tr("桌面备份"), "", func() {
			b := actionBtn("export-desktop", a.tr("导出"), pal).Disabled(a.busy)
			b.OnClick(func() {
				a.exportProfiles(true)
			})
		})
		settingRow(pal, a.tr("读取备份"), "", func() {
			b := actionBtn("read-backup", a.tr("读取"), pal).Disabled(a.busy)
			b.OnClick(func() {
				a.pick("选择 Android v1 备份", func(path string) {
					a.settings.backupPending = nil
					a.run("检查备份", func(ctx context.Context) (completion, error) {
						lib, err := backup.ReadBundle(path, builtinOverrides())
						if err != nil {
							return nil, err
						}
						if ctx.Err() != nil {
							return nil, ctx.Err()
						}
						return func() {
							a.settings.backupPending = &lib
							a.invalidate()
						}, nil
					})
				})
			})
		})
		settingRow(pal, a.tr("恢复前快照"), "", func() {
			b := actionBtn("read-snapshot", a.tr("读取"), pal).Disabled(a.busy)
			b.OnClick(func() {
				a.run("读取快照", func(context.Context) (completion, error) {
					lib, err := a.db.LoadRestoreSnapshot()
					if err != nil {
						return nil, err
					}
					if len(lib.Profiles) == 0 && lib.Appearance == nil && lib.Desktop == nil {
						return nil, errors.New("暂无恢复前快照")
					}
					lib.UseDesktop()
					return func() {
						a.settings.backupPending = &lib
						a.invalidate()
					}, lib.Validate()
				})
			})
		})
	})

	incoming := a.settings.backupPending
	if incoming == nil {
		return
	}
	local := *a.library.Get()
	merged := backup.Merge(local, incoming.Library)
	added := len(merged.Profiles) - len(local.Profiles)
	summary := fmt.Sprintf("本机 %d · 备份 %d · 新增 %d", len(local.Profiles), len(incoming.Profiles), added)
	settingsGroup(pal, a.tr("待恢复"), "", func() {
		settingRow(pal, a.tr("配置"), summary, func() {})
		if incoming.Desktop != nil {
			settingRow(pal, a.tr("桌面设置"), "", func() {})
		}
		if app := incoming.Appearance; app != nil {
			settingRow(pal, a.tr("外观"), fmt.Sprintf("%s  #%06X", incoming.Settings(a.cfg.Peek()).Theme, app.Color&0xffffff), func() {})
		}
		if incoming.Backends != nil {
			settingRow(pal, a.tr("控制器"), fmt.Sprintf("%d", len(*incoming.Backends)), func() {})
		}
		for _, p := range incoming.Profiles[:min(8, len(incoming.Profiles))] {
			settingRow(pal, p.Name, fmt.Sprintf("%d 条覆写", len(p.Overrides)), func() {})
		}
		settingRow(pal, a.tr("恢复"), "", func() {
			mergeBtn := primaryBtn("restore-merge", a.tr("合并新增项"), pal).Disabled(a.busy)
			mergeBtn.OnClick(func() {
				a.restore(*incoming, true)
			})
			overwriteBtn := actionBtn("restore-overwrite", a.tr("覆盖恢复"), pal).Disabled(a.busy)
			overwriteBtn.OnClick(func() {
				a.restore(*incoming, false)
			})
			cancel := actionBtn("restore-cancel", a.tr("取消"), pal)
			cancel.OnClick(func() {
				a.settings.backupPending = nil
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
	previous.WithDesktop(cfg)
	state := a.local.Peek()
	old, _ := prev.Current()
	oldKey := a.keys[old.ID]
	a.run("校验并恢复配置库", func(ctx context.Context) (completion, error) {
		incoming.UseDesktop()
		if merge {
			incoming = incoming.MergeWith(previous)
		}
		next := incoming.Library
		settings := incoming.Settings(cfg)
		settings.Normalize()
		fallback := ""
		if settings.Network == model.Tun && !a.tunAvailable(settings.Kernel) {
			settings.Network = model.CoreOnly
			fallback += " · 当前环境改用仅运行内核"
		}
		list := previous.Backends
		if incoming.Backends != nil {
			list = incoming.Backends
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
		if err := a.db.Commit(ctx, model.RestoreState{Snapshot: previous, Profiles: next, Settings: settings, Backends: list}); err != nil {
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
			a.cfg.Set(settings)
			a.theme(settings)
			a.order.Set(settings.Order)
			a.layout.Set(settings.Layout)
			a.collapsed.Set(settings.Collapsed)
			a.setSidebarWidth(settings.SidebarWidth)
			a.backends.Set(list)
			a.library.Set(&next)
			a.settings.backupPending = nil
			a.settings.toast = "配置库已恢复"
			a.settings.network = a.newNetworkSettings()
			a.settings.appearance = a.appearanceDraft(settings)
			a.navigate("配置")
			a.notice.Set("配置库已恢复，请确认当前配置后启动" + fallback)
			a.invalidate()
		}, nil
	})
}
