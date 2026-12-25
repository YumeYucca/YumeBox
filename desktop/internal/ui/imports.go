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
	"net/url"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/profile"

	"github.com/egoist/mygo"
)

func (a *workspace) canImportProfile() bool {
	if a.form.Peek() != nil {
		a.focusEditor()
		a.problem.Set("请先保存或放弃当前编辑")
		return false
	}
	return !a.conflict(draftTask | libraryTask)
}

func (a *workspace) importProfile() {
	if !a.canImportProfile() {
		return
	}
	raw := strings.TrimSpace(a.subscriptionURL.Peek())
	if raw == "" {
		dialogTitle := a.tr("打开本地配置")
		filterName := a.tr("配置文件")
		a.run(draftTask|libraryTask|dialogTask, "打开本地配置", func(ctx context.Context) (completion, error) {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
				Title: dialogTitle,
				Filters: []mygo.FileFilter{
					{Name: filterName, Extensions: []string{"yaml", "yml", "age"}},
				},
			})
			if err != nil || len(paths) == 0 {
				return nil, err
			}
			return func() {
				if ctx.Err() == nil {
					a.importPath(paths[0])
				}
			}, nil
		})
		return
	}
	p, ok := a.subscriptionProfile(raw)
	if !ok {
		return
	}
	a.subscriptionURL.Set(p.Source)
	a.loadProfile("处理配置", func(ctx context.Context) (profile.Profile, error) {
		return profile.Fetch(ctx, p)
	})
}

func (a *workspace) importPath(path string) {
	if !a.canImportProfile() {
		return
	}
	a.navigate("配置")
	a.loadProfile("读取配置", func(context.Context) (profile.Profile, error) {
		return profile.FromFile(path)
	})
}

func (a *workspace) loadProfile(title string, load func(context.Context) (profile.Profile, error)) {
	a.problem.Set("")
	a.run(draftTask|libraryTask, title, func(ctx context.Context) (completion, error) {
		p, err := load(ctx)
		if err != nil {
			return nil, err
		}
		return func() {
			if ctx.Err() != nil {
				return
			}
			if p.Encrypted() {
				a.beginDraft(p, profileSettings)
				a.problem.Set("请填写 AGE 密钥")
				return
			}
			a.changeLibrary(a.library.Peek().With(p), libraryChange{scope: draftTask, updated: &p})
		}, nil
	})
}

func (a *workspace) openLink(raw string) {
	// External links need an explicit import before contacting the subscription.
	if p, ok := a.subscriptionProfile(strings.TrimSpace(raw)); ok {
		a.navigate("配置")
		a.subscriptionURL.Set(p.Source)
	}
}

func (a *workspace) subscriptionProfile(raw string) (profile.Profile, bool) {
	u, err := url.Parse(raw)
	if err != nil {
		a.problem.Set("订阅链接无效")
		return profile.Profile{}, false
	}
	if u.Scheme == "clash" || u.Scheme == "clashmeta" || u.Scheme == "yumebox" {
		raw = u.Query().Get("url")
	}
	p := profile.New("")
	p.Source = raw
	if !p.Remote() {
		a.problem.Set("订阅链接无效")
		return profile.Profile{}, false
	}
	return p, true
}
