// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"fmt"

	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/desktop/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	"github.com/egoist/mygo"
)

func overrideType(ext string) string {
	if ext == "js" {
		return "JavaScript"
	}
	return "YAML"
}

func (a *workspace) viewOverride(choice overrideChoice, selectFile func(*model.OverrideFile)) {
	if file, ok := a.cfg.Peek().OverrideLibrary.Find(choice.id); ok {
		selectFile(&file)
		return
	}
	for _, builtin := range override.BuiltIns() {
		if builtin.ID != choice.id {
			continue
		}
		content, err := builtin.Read(a.overrideAssets)
		if err != nil {
			a.problem.Set(err.Error())
			return
		}
		selectFile(&model.OverrideFile{ID: builtin.ID, Name: choice.name, Ext: builtin.Ext, Content: content})
		return
	}
}

func (a *workspace) importOverrides(selectFile func(*model.OverrideFile)) {
	library := a.cfg.Peek().OverrideLibrary
	title := a.tr("导入覆写")
	parent := a.win.Load()
	a.run(runtimeChange|dialogTask, "导入覆写", func(ctx context.Context) (completion, error) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: parent, Title: title, Multiple: true,
			Filters: []mygo.FileFilter{{Name: "YAML / JavaScript", Extensions: []string{"yaml", "yml", "js"}}},
		})
		if err != nil || len(paths) == 0 {
			return nil, err
		}
		files := make([]model.OverrideFile, 0, len(paths))
		for _, path := range paths {
			file, err := override.Import(path)
			if err != nil {
				return nil, err
			}
			if err := a.checkOverrideFile(ctx, file); err != nil {
				return nil, err
			}
			files = append(files, file)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		next := library.WithFiles(files...)
		if err := a.settingsSvc.SaveOverrideLibrary(next); err != nil {
			return nil, err
		}
		return func() {
			a.publishOverrideLibrary(next)
			selectFile(&files[0])
		}, nil
	})
}

func (a *workspace) checkOverrideFile(ctx context.Context, file model.OverrideFile) error {
	if err := override.CheckNative(ctx, a.overrideAssets, []override.Input{{Ext: file.Ext, Content: file.Content}}); err != nil {
		return fmt.Errorf("%s · %w", file.Name, err)
	}
	return nil
}

func (a *workspace) publishOverrideLibrary(library *model.OverrideLibrary) {
	cfg := a.cfg.Peek()
	cfg.OverrideLibrary = library
	a.cfg.Set(cfg)
}

func (a *workspace) changeOverrideLibrary(next *model.OverrideLibrary, profileID string, edited *model.OverrideFile, done func()) {
	previous := a.cfg.Peek()
	cfg := previous
	cfg.OverrideLibrary = next
	profiles := a.library.Peek()
	current := a.local.Peek()
	active, activeOK := profiles.Find(current.ProfileID)
	reload := activeOK && current.Phase == engine.Running && !a.remote.Peek() &&
		override.ExecutionChanged(previous.OverrideLibrary, next, active.ID)
	check, exists := profiles.Find(profileID)
	if profileID != "" && !exists {
		a.problem.Set("配置不存在")
		return
	}
	if reload {
		check = active
	}
	key := a.keys[check.ID]
	a.run(runtimeChange, "保存覆写", func(ctx context.Context) (completion, error) {
		if edited != nil {
			if err := override.ValidateFile(*edited); err != nil {
				return nil, fmt.Errorf("%s · %w", edited.Name, err)
			}
			if err := a.checkOverrideFile(ctx, *edited); err != nil {
				return nil, err
			}
		}
		var publish completion
		if check.ID != "" && override.ExecutionChanged(previous.OverrideLibrary, next, check.ID) {
			if check.Encrypted() && key == "" {
				var err error
				key, err = a.secrets.Get(ctx, secretsvc.AgeKey(check.ID))
				if err != nil {
					return nil, err
				}
			}
			if reload {
				var err error
				publish, err = a.launch(ctx, check, key, cfg)
				if err != nil {
					return publish, err
				}
			} else if err := a.core.Verify(ctx, check, key, cfg); err != nil {
				return nil, err
			}
		}
		if !reload && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err := a.settingsSvc.SaveOverrideLibrary(next); err != nil {
			if reload {
				undo, rollback := a.launch(a.background, active, key, previous)
				return undo, errors.Join(err, rollback)
			}
			return nil, err
		}
		return func() {
			if publish != nil {
				publish()
			}
			a.publishOverrideLibrary(next)
			done()
		}, nil
	})
}
