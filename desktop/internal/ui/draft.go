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
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	secretsvc "github.com/YumeYucca/YumeBox/desktop/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"

	"github.com/egoist/mygo/ui/editor"
)

type draftMode int

const (
	profileSettings draftMode = iota
	profileCode
)

type draft struct {
	original          profile.Profile
	originalKey       string
	p                 profile.Profile
	name, source, key *Signal[string]
	doc               *editor.State

	mode           draftMode
	confirmDiscard *Signal[bool]
}

func (d *draft) dirty() bool {
	p := d.original
	return d.name.Peek() != p.Name || d.source.Peek() != p.Source || d.key.Peek() != d.originalKey ||
		d.doc != nil && d.doc.Buffer.Modified() ||
		d.p.Encrypted() && !bytes.Equal(d.p.Content, p.Content)
}

func (a *workspace) edit(p profile.Profile) {
	a.beginDraft(p, profileCode)
}

func (a *workspace) beginDraft(p profile.Profile, mode draftMode) {
	if j := a.activeJob(libraryTask); j != nil && j.scope&switchTask == 0 && j.profileID == p.ID {
		a.problem.Set(a.tr("操作进行中") + " · " + a.tr(j.title))
		return
	}
	if a.conflict(draftTask) {
		return
	}
	if existing := a.form.Peek(); existing != nil {
		if existing.mode == profileCode && mode == profileCode && existing.p.ID == p.ID {
			a.focusEditor()
			return
		}
		if existing.dirty() {
			if existing.mode != profileCode {
				a.navigate("配置")
			} else {
				a.focusEditor()
			}
			a.problem.Set("请先保存或放弃当前编辑")
			return
		}
		a.clearDraft()
	}
	a.openDraft(p, mode)
}

func (a *workspace) openDraft(p profile.Profile, mode draftMode) *draft {
	if mode == profileCode && p.Encrypted() {
		mode = profileSettings
	}
	key := a.keys[p.ID]
	d := &draft{
		original: p, originalKey: key, p: p, mode: mode,
		name: NewSignal(p.Name), source: NewSignal(p.Source), key: NewSignal(key),
		confirmDiscard: NewSignal(false),
	}
	if mode != profileCode {
		a.form.Set(d)
		a.navigate("配置")
		a.profileDialogOpen.Set(true)
		if p.Encrypted() && key == "" {
			id := p.ID
			a.workers.Go(func() {
				stored, err := a.secrets.Get(a.background, secretsvc.AgeKey(id))
				if err != nil || stored == "" {
					return
				}
				a.update(func() {
					if a.form.Peek() != d || d.key.Peek() != "" {
						return
					}
					a.keys[id] = stored
					d.originalKey = stored
					d.key.Set(stored)
				})
			})
		}
		return d
	}
	a.openEditor(d)
	return d
}

func (a *workspace) editorDraft() *draft {
	d := a.form.Get()
	if d != nil && d.mode != profileCode {
		return nil
	}
	return d
}

func (a *workspace) clearDraft() {
	a.form.Set(nil)
	a.profileDialogOpen.Set(false)
	if w := a.editWin; w != nil {
		a.editWin = nil
		w.Destroy()
	}
}

func (d *draft) collect() (profile.Profile, error) {
	p := d.p
	if d.doc != nil {
		if d.doc.Buffer.Modified() {
			var content bytes.Buffer
			if _, err := d.doc.Buffer.WriteTo(&content); err != nil {
				return p, err
			}
			p.Content = content.Bytes()
		}
		return p, nil
	}
	p.Name = strings.TrimSpace(d.name.Peek())
	if !p.Remote() {
		if p.Name == "" {
			return p, fmt.Errorf("请填写配置名称")
		}
		return p, nil
	}
	p.Source = strings.TrimSpace(d.source.Peek())
	if p.Source != d.p.Source && !p.Remote() {
		return p, fmt.Errorf("订阅链接无效")
	}
	if p.Name == "" && p.Source == d.p.Source {
		p.Name = d.p.Name
	}
	return p, nil
}

func (a *workspace) saveDraft(d *draft) {
	p, err := d.collect()
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	key := strings.TrimSpace(d.key.Peek())
	previousSource := d.p.Source
	a.problem.Set("")
	a.run(draftTask|libraryTask, "处理配置", func(ctx context.Context) (completion, error) {
		if p.Source != previousSource {
			fresh, err := profile.Fetch(ctx, p)
			if err != nil {
				return nil, err
			}
			p = fresh
		}
		if len(p.Content) == 0 {
			return nil, fmt.Errorf("请输入订阅链接或 YAML 内容")
		}
		if p.Name == "" {
			return nil, fmt.Errorf("请填写配置名称")
		}
		if p.UpdatedAt == 0 {
			p.UpdatedAt = time.Now().UnixMilli()
		}
		return func() {
			if ctx.Err() != nil || a.form.Peek() != d {
				return
			}
			if p.Encrypted() && key == "" {
				if d.mode == profileCode {
					a.clearDraft()
					if a.showWindow != nil {
						a.showWindow()
					}
				}
				form := a.openDraft(p, profileSettings)
				form.original, form.originalKey = d.original, d.originalKey
				a.problem.Set("请填写 AGE 密钥")
				return
			}
			a.changeLibrary(a.library.Peek().With(p), libraryChange{scope: draftTask, updated: &p, key: key})
		}, nil
	})
}
