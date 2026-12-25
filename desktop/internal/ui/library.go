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
	"errors"
	"fmt"

	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/desktop/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
)

func (a *workspace) prefetch(ctx context.Context, p profile.Profile) (engine.ProviderReport, error) {
	return a.core.Prefetch(ctx, p, func(current, total int) {
		a.update(func() {
			if ctx.Err() == nil {
				a.progress(ctx, fmt.Sprintf(a.tr("预取 Provider · %d / %d"), current, total))
			}
		})
	})
}

// Cards and tray entries may outlive the library snapshot that rendered them.
func (a *workspace) selectProfile(id string) {
	if a.remote.Peek() {
		a.problem.Set("请先断开远程控制器")
		return
	}
	if a.background.Err() != nil {
		return
	}
	if j := a.activeJob(switchTask); j != nil {
		// A click on the currently active profile also supersedes any queued choice.
		if j.ctx.Err() == nil {
			j.nextProfile = id
			if id == j.profileID {
				j.nextProfile = ""
			}
		}
		return
	}
	l := *a.library.Peek()
	if _, ok := l.Find(id); !ok {
		a.problem.Set("配置不存在")
		return
	}
	if l.Active == id {
		return
	}
	l.Active = id
	a.changeLibrary(l, libraryChange{scope: switchTask})
}

type libraryChange struct {
	scope          taskScope
	updated        *profile.Profile
	key, removedID string
}

func (a *workspace) changeLibrary(l profile.Library, change libraryChange) {
	scope, updated, key := change.scope, change.updated, change.key
	current := a.local.Peek()
	cfg := a.cfg.Peek()
	previous := a.library.Peek()
	active, _ := l.Current()
	old, _ := previous.Current()
	oldKey := a.keys[old.ID]
	activeKey := a.keys[active.ID]
	if updated != nil && updated.ID == active.ID {
		activeKey = key
	}
	reload := current.Phase == engine.Running && (l.Active != previous.Active || updated != nil && updated.ID == active.ID)
	scope |= libraryTask
	if reload || scope&switchTask != 0 {
		scope |= runtimeTask
	}
	j := &job{scope: scope, title: "校验并保存配置", profileID: change.removedID}
	if updated != nil {
		j.profileID = updated.ID
	} else if scope&switchTask != 0 {
		j.profileID = l.Active
		j.title = a.tr("切换配置") + " · " + active.Name
	}
	continueSelection := func() {
		if j.nextProfile != "" && j.ctx.Err() == nil && !a.stopPending {
			if reload {
				state := a.local.Peek()
				if state.Phase != engine.Running || state.ProfileID != a.library.Peek().Active || a.client == nil {
					return
				}
			}
			a.selectProfile(j.nextProfile)
		}
	}
	a.runJob(j, func(ctx context.Context) (completion, error) {
		var publish completion
		var err error
		var report engine.ProviderReport
		if updated != nil {
			report, err = a.prefetch(ctx, *updated)
			if err != nil {
				return nil, err
			}
		}
		if updated != nil && updated.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(updated.ID)); e == nil {
				key = stored
				if updated.ID == active.ID {
					activeKey = stored
				}
			}
		}
		if updated != nil && (!reload || updated.ID != l.Active) {
			if _, err = a.core.Verify(ctx, *updated, key, cfg); err != nil {
				return nil, err
			}
		}
		if reload {
			if active.Encrypted() && activeKey == "" {
				if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(active.ID)); e == nil {
					activeKey = stored
				}
			}
			publish, err = a.launch(ctx, active, activeKey, cfg)
			if err != nil {
				// Start may leave the old process running or recover it. Only those
				// outcomes still agree with the saved library. A save failure below
				// must end the chain even when its compensating launch succeeds.
				if scope&switchTask != 0 && publish != nil && ctx.Err() == nil {
					state := a.core.Snapshot()
					if old.ID != "" && current.ProfileID == old.ID && state.Phase == engine.Running && state.ProfileID == old.ID {
						return func() {
							// Compilation can fail before touching the current process.
							if state.Generation != current.Generation || a.client == nil {
								publish()
							}
							continueSelection()
						}, err
					}
				}
				return publish, err
			}
		}
		if ctx.Err() != nil && !reload {
			return nil, ctx.Err()
		}
		if err = a.db.SaveProfiles(*previous, l); err != nil {
			if reload {
				if old.Encrypted() && oldKey == "" {
					if stored, e := a.secrets.Get(a.background, secretsvc.AgeKey(old.ID)); e == nil {
						oldKey = stored
					}
				}
				undo, e := a.launch(a.background, old, oldKey, cfg)
				return undo, errors.Join(err, e)
			}
			return nil, err
		}
		if updated != nil {
			if updated.Encrypted() && key != "" {
				_ = a.secrets.Set(ctx, secretsvc.AgeKey(updated.ID), key)
			} else if !updated.Encrypted() {
				_ = a.secrets.Delete(ctx, secretsvc.AgeKey(updated.ID))
			}
		}
		if change.removedID != "" {
			_ = a.secrets.Delete(ctx, secretsvc.AgeKey(change.removedID))
		}
		return func() {
			if publish != nil {
				publish()
			}
			a.library.Set(&l)
			if active.Encrypted() && activeKey != "" {
				a.keys[active.ID] = activeKey
				delete(a.missingKey, active.ID)
			}
			if updated != nil {
				if updated.Encrypted() && key != "" {
					a.keys[updated.ID] = key
					delete(a.missingKey, updated.ID)
				} else {
					delete(a.keys, updated.ID)
				}
			}
			if change.removedID != "" {
				delete(a.keys, change.removedID)
				delete(a.missingKey, change.removedID)
			}
			if scope&switchTask != 0 {
				continueSelection()
				return
			}
			if scope&draftTask != 0 && updated != nil {
				if updated.Source != "" && a.subscriptionURL.Peek() == updated.Source {
					a.subscriptionURL.Set("")
				}
				if d := a.form.Peek(); d != nil && updated.ID == d.p.ID {
					a.clearDraft()
				}
			}
			if report.Failed > 0 {
				a.notice.Set(fmt.Sprintf(a.tr("配置已保存 · %d 个 Provider 预取失败，可在扩展资源中重试"), report.Failed))
			} else {
				a.notice.Set("配置已保存")
			}
		}, nil
	})
}

func (a *workspace) updateProfile(p profile.Profile) {
	// The tray can also request a refresh while this profile is being edited.
	if d := a.form.Peek(); d != nil && d.p.ID == p.ID {
		a.focusEditor()
		a.problem.Set("请先保存或放弃当前编辑")
		return
	}
	key := a.keys[p.ID]
	lib := a.library.Peek()
	a.runJob(&job{scope: libraryTask, title: "更新订阅", profileID: p.ID}, func(ctx context.Context) (completion, error) {
		if p.Encrypted() && key == "" {
			if stored, e := a.secrets.Get(ctx, secretsvc.AgeKey(p.ID)); e == nil {
				key = stored
			}
		}
		fresh, err := profile.Fetch(ctx, p)
		if err != nil {
			return nil, err
		}
		return func() {
			if ctx.Err() == nil {
				a.changeLibrary(lib.With(fresh), libraryChange{updated: &fresh, key: key})
			}
		}, nil
	})
}
