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

func (a *workspace) backupPage(c *ui.Context, pal *palette) {
	settingsGroup(c, pal, a.tr("备份"), a.tr("ZIP 含明文订阅、节点和后端地址，可能包含访问密钥。请妥善保管。"), func() {
		settingRow(c, pal, a.tr("导出 Android v1"), "", func() {
			b := actionBtn(c, "export-android", a.tr("导出"), pal).Disabled(a.busy.Get())
			if b.Clicked() {
				a.exportProfiles(false)
			}
		})
		settingRow(c, pal, a.tr("导出桌面备份"), a.tr("包含网络与启动行为及外观设置"), func() {
			b := actionBtn(c, "export-desktop", a.tr("导出"), pal).Disabled(a.busy.Get())
			if b.Clicked() {
				a.exportProfiles(true)
			}
		})
		settingRow(c, pal, a.tr("读取备份"), a.tr("从 Android v1 或桌面备份 ZIP 读取"), func() {
			b := actionBtn(c, "read-backup", a.tr("读取备份"), pal).Disabled(a.busy.Get())
			if b.Clicked() {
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
			}
		})
		settingRow(c, pal, a.tr("读取恢复前快照"), "", func() {
			b := actionBtn(c, "read-snapshot", a.tr("读取快照"), pal).Disabled(a.busy.Get())
			if b.Clicked() {
				a.run("读取快照", func(context.Context) (completion, error) {
					lib, err := a.db.LoadRestoreSnapshot()
					if err != nil {
						return nil, err
					}
					if len(lib.Profiles) == 0 && lib.Appearance == nil {
						return nil, errors.New("暂无恢复前快照")
					}
					return func() {
						a.settings.backupPending = &lib
						a.invalidate()
					}, lib.Validate()
				})
			}
		})
	})

	incoming := a.settings.backupPending
	if incoming == nil {
		return
	}
	local := *a.library.Get()
	merged := backup.Merge(local, incoming.Library)
	added := len(merged.Profiles) - len(local.Profiles)
	summary := fmt.Sprintf("本机 %d 份，备份 %d 份，新增 %d 份，重复 %d 份", len(local.Profiles), len(incoming.Profiles), added, len(incoming.Profiles)-added)
	settingsGroup(c, pal, a.tr("待恢复备份"), a.tr("请确认来源可信。恢复将校验并执行覆写，保存恢复前快照，停止本机内核。合并保留本机外观及同 ID 项，覆盖替换备份所含类别。加密配置在输入密钥后校验。"), func() {
		settingRow(c, pal, a.tr("配置"), summary, func() {})
		if incoming.Desktop != nil {
			settingRow(c, pal, a.tr("桌面设置"), a.tr("含网络与启动行为，覆盖前请确认备份来源"), func() {})
		}
		if app := incoming.Appearance; app != nil {
			settingRow(c, pal, a.tr("外观"), fmt.Sprintf("%s  #%06X  ·  文案与作者", incoming.Settings(a.cfg.Peek()).Theme, app.Color&0xffffff), func() {})
		}
		if incoming.Backends != nil {
			settingRow(c, pal, a.tr("外部控制器"), fmt.Sprintf("%d 个 · 恢复后手动连接", len(*incoming.Backends)), func() {})
		}
		for _, p := range incoming.Profiles[:min(8, len(incoming.Profiles))] {
			settingRow(c, pal, p.Name, fmt.Sprintf("%d 条覆写", len(p.Overrides)), func() {})
		}
		settingRow(c, pal, a.tr("恢复"), "", func() {
			mergeBtn := primaryBtn(c, "restore-merge", a.tr("合并新增项"), pal).Disabled(a.busy.Get())
			if mergeBtn.Clicked() {
				a.restore(*incoming, true)
			}
			overwriteBtn := actionBtn(c, "restore-overwrite", a.tr("覆盖恢复"), pal).Disabled(a.busy.Get())
			if overwriteBtn.Clicked() {
				a.restore(*incoming, false)
			}
			cancel := actionBtn(c, "restore-cancel", a.tr("取消"), pal)
			if cancel.Clicked() {
				a.settings.backupPending = nil
			}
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
			a.sidebarWidth = settings.SidebarWidth
			a.backends.Set(list)
			a.library.Set(&next)
			a.settings.backupPending = nil
			a.settings.network = a.newNetworkSettings()
			a.settings.appearance = a.appearanceDraft(settings)
			a.navigate("配置")
			a.notice.Set("配置库已恢复，请确认当前配置后启动" + fallback)
			a.invalidate()
		}, nil
	})
}
