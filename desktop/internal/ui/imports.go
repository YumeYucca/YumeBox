// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"

	"github.com/egoist/mygo"
)

func (a *workspace) importQR(path string) {
	a.run("读取二维码", func(ctx context.Context) (completion, error) {
		link, err := profile.ReadQR(path)
		if err != nil {
			return nil, err
		}
		return func() { a.openLink(link) }, nil
	})
}

func (a *workspace) importPath(path string) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg":
		a.importQR(path)
		return
	}
	a.run("读取配置", func(ctx context.Context) (completion, error) {
		p, err := profile.FromFile(path)
		if err != nil {
			return nil, err
		}
		return func() { a.edit(p) }, nil
	})
}

func (a *workspace) pick(title string, accept func(string)) {
	a.run(title, func(context.Context) (completion, error) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: title})
		if err != nil || len(paths) == 0 {
			return nil, err
		}
		return func() { accept(paths[0]) }, nil
	})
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
		a.edit(p)
	} else {
		a.problem.Set("请选择包含 HTTP(S) 订阅的二维码或链接")
	}
}
