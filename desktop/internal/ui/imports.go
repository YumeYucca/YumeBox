// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo"
)

func (a *workspace) importQR(path string) {
	a.run(draftTask, "读取二维码", func(ctx context.Context) (completion, error) {
		link, err := profile.ReadQR(path)
		if err != nil {
			return nil, err
		}
		return func() {
			if ctx.Err() == nil {
				a.openLink(link)
			}
		}, nil
	})
}

func (a *workspace) importPath(path string) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg":
		a.importQR(path)
		return
	}
	a.run(draftTask, "读取配置", func(ctx context.Context) (completion, error) {
		p, err := profile.FromFile(path)
		if err != nil {
			return nil, err
		}
		return func() {
			if ctx.Err() == nil {
				a.reviewImport(p)
			}
		}, nil
	})
}

func (a *workspace) pick(scope taskScope, title string, accept func(string)) {
	a.run(scope|dialogTask, title, func(ctx context.Context) (completion, error) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: title})
		if err != nil || len(paths) == 0 {
			return nil, err
		}
		return func() {
			if ctx.Err() == nil {
				accept(paths[0])
			}
		}, nil
	})
}

func (a *workspace) importClipboard() {
	raw := strings.TrimSpace(mygo.Clipboard.ReadText())
	if raw == "" {
		a.problem.Set("剪贴板中没有文本")
		return
	}
	p := profile.New("")
	p.Source = raw
	if !p.Remote() {
		p.Source = ""
		p.Name = a.tr("剪贴板")
		p.Content = []byte(raw)
	}
	a.reviewImport(p)
}

func (a *workspace) openLink(raw string) {
	u, err := url.Parse(raw)
	if err != nil {
		a.problem.Set("订阅链接格式错误")
		return
	}
	if u.Scheme == "clash" || u.Scheme == "clashmeta" || u.Scheme == "yumebox" {
		raw = u.Query().Get("url")
	}
	p := profile.New("")
	p.Source = raw
	if p.Remote() {
		a.reviewImport(p)
	} else {
		a.problem.Set("请选择包含 HTTP(S) 订阅的二维码或链接")
	}
}
