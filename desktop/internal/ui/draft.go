// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo/ui/editor"
)

type draftMode int

const (
	importSettings draftMode = iota
	profileSettings
	profileCode
)

type draft struct {
	original                           profile.Profile
	originalKey                        string
	p                                  profile.Profile
	name, source, agent, interval, key *Signal[string]
	advanced                           *Signal[bool]
	doc                                *editor.State

	mode           draftMode
	confirmDiscard *Signal[bool]
}

func (d *draft) dirty() bool {
	p := d.original
	return d.name.Peek() != p.Name || d.agent.Peek() != p.UserAgent || d.source.Peek() != p.Source ||
		d.key.Peek() != d.originalKey || d.interval.Peek() != strconv.FormatInt(p.Interval/3600000, 10) ||
		!reflect.DeepEqual(d.p.Files, p.Files) || d.doc != nil && d.doc.Buffer.Modified() ||
		d.p.Encrypted() && !bytes.Equal(d.p.Content, p.Content)
}

func (a *workspace) edit(p profile.Profile) {
	a.beginDraft(p, profileCode)
}

func (a *workspace) reviewImport(p profile.Profile) {
	a.beginDraft(p, importSettings)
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
	delete(a.switches, "advanced")
	if mode == profileCode && p.Encrypted() {
		mode = profileSettings
	}
	key := a.keys[p.ID]
	d := &draft{
		original: p, originalKey: key, p: p, mode: mode,
		name: NewSignal(p.Name), source: NewSignal(p.Source), agent: NewSignal(p.UserAgent),
		interval: NewSignal(strconv.FormatInt(p.Interval/3600000, 10)), key: NewSignal(key),
		advanced: NewSignal(false), confirmDiscard: NewSignal(false),
	}
	if mode != profileCode {
		a.form.Set(d)
		a.navigate("配置")
		a.profileDrawer.Set(true)
		return d
	}
	a.openEditor(d, p)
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
	a.profileDrawer.Set(false)
	if w := a.previewWin; w != nil {
		w.Destroy()
	}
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
	p.Source = strings.TrimSpace(d.source.Peek())
	p.UserAgent = d.agent.Peek()
	hours, err := strconv.Atoi(d.interval.Peek())
	if err != nil || hours < 0 || hours > 8760 {
		return p, fmt.Errorf("更新间隔请输入 0–8760 小时")
	}
	p.Interval = int64(hours) * 3600000
	if p.Source != "" && !p.Remote() && !(p.AndroidType == "File" && p.Source == d.p.Source) {
		return p, fmt.Errorf("订阅链接无效")
	}
	if p.Name == "" && !p.Remote() {
		return p, fmt.Errorf("请填写配置名称")
	}
	return p, nil
}

type draftAction int

const (
	editContent draftAction = iota
	previewContent
	saveProfile
)

func (a *workspace) submit(d *draft, action draftAction) {
	p, err := d.collect()
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	key := d.key.Peek()
	cfg := a.cfg.Peek()
	previousSource := d.p.Source
	scope := draftTask
	if action == saveProfile {
		scope |= libraryTask
	}
	a.run(scope, "处理配置", func(ctx context.Context) (completion, error) {
		if d.doc == nil && p.Remote() && (len(p.Content) == 0 || p.Source != previousSource) {
			var e error
			p, e = profile.Fetch(ctx, p, cfg.UserAgent)
			if e != nil {
				return nil, e
			}
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if p.Encrypted() && (key == "" || action == editContent) {
			return func() {
				if ctx.Err() != nil || a.form.Peek() != d {
					return
				}
				if d.mode == profileCode {
					a.clearDraft()
				}
				form := a.openDraft(p, d.mode)
				form.original, form.originalKey = d.original, d.originalKey
				form.key.Set(key)
				if key == "" {
					a.problem.Set("请填写 AGE 密钥")
				}
			}, nil
		}
		if action == editContent {
			return func() {
				if ctx.Err() == nil && a.form.Peek() == d {
					a.openEditor(d, p)
				}
			}, nil
		}
		if len(p.Content) == 0 {
			return nil, fmt.Errorf("请输入订阅链接或 YAML 内容")
		}
		if p.Name == "" {
			return nil, fmt.Errorf("请填写配置名称")
		}
		// Save the exact subscription response inspected, against the current library.
		save := func() {
			if p.UpdatedAt == 0 {
				p.UpdatedAt = time.Now().UnixMilli()
			}
			if a.form.Peek() == d {
				a.changeLibrary(a.library.Peek().With(p), libraryChange{scope: draftTask, updated: &p, key: key})
			}
		}
		if action == previewContent {
			result, err := a.core.Inspect(ctx, p, key, cfg)
			if err != nil {
				return nil, err
			}
			return func() {
				if ctx.Err() == nil && a.form.Peek() == d {
					a.openInspection(result, save)
				}
			}, nil
		}
		return func() {
			if ctx.Err() == nil {
				save()
			}
		}, nil
	})
}
