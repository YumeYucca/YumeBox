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
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type heroSource struct {
	icon, label string
	configured  bool
}

func (a *workspace) heroSource() heroSource {
	if a.remote.Get() {
		endpoint := a.connected.Get()
		if endpoint == "" {
			endpoint = a.tr("外部控制器")
		}
		return heroSource{"server", endpoint, true}
	}
	if p, ok := a.library.Get().Current(); ok {
		return heroSource{"folder", p.Name, true}
	}
	return heroSource{"folder", a.tr("拖入 YAML 文件，或添加订阅链接。"), false}
}

func homePolicyPath(snap *proxy.Snapshot, route homeRoute) []string {
	if snap == nil || route.mode == "direct" {
		return nil
	}
	var path []string
	for name := route.group; name != ""; {
		group := snap.Proxies[name]
		if group.All == nil || slices.Contains(path, name) {
			break
		}
		path = append(path, name)
		name = group.Now
	}
	for i, group := range path {
		path[i] = proxyGroupLabel(group)
	}
	return path
}

const (
	heroMetaIcon = 17
	heroMetaGap  = 7
)

func heroText() s.Attr {
	return s.Of(s.FontSize(fontPx(15)), s.FontWeight(500), s.LineHeight(1.4),
		s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
}

func (a *workspace) heroBreadcrumbs(pal *palette, metaRow s.Attr, source ui.Reader[heroSource], route ui.Reader[homeRoute]) {
	path := ui.NewMemoFunc(func() []string { return homePolicyPath(a.data.Get(), route.Get()) }, slices.Equal)
	ui.Dynamic(func() {
		root := source.Get()
		row := ui.Row().Style(metaRow, s.MarginTop(20), homeFade)
		if !root.configured {
			row.Children(func() {
				symbol(root.icon, heroMetaIcon).Style(s.TextColor(pal.textMuted))
				ui.Text(root.label).Style(heroText(), s.TextColor(pal.textMuted)).TooltipTruncated()
			})
			return
		}
		if a.remote.Get() && a.data.Get() == nil {
			if errText := a.controllerError.Get(); errText != "" {
				msg := a.tr(errText)
				row.Children(func() {
					ui.ButtonBase().Key("home-controller-error").Label(msg).Tooltip(msg).Style(
						s.Align(s.Center), s.Gap(heroMetaGap), s.MinWidth(0), s.Radius(8), s.Padding(2, 6, 2, 0),
						s.TextColor(pal.danger), s.Hover(s.Background(pal.rowHover)), s.Pressed(s.Background(pal.rowPressed)),
					).OnClick(func() { a.openSettings("controller") }).Children(func() {
						symbol(root.icon, heroMetaIcon).Style(s.TextColor(pal.danger), s.NoShrink(true))
						ui.Text(msg).Style(heroText(), s.TextColor(pal.danger)).TooltipTruncated()
					})
				})
				return
			}
		}
		homeBreadcrumbs(row, pal, root.icon, root.label, path.Get())
	})
}

func homeBreadcrumbs(row ui.Element, pal *palette, icon, root string, path []string) {
	var full strings.Builder
	full.WriteString(root)
	for _, group := range path {
		full.WriteString(" › ")
		full.WriteString(group)
	}
	row.Key("home-breadcrumbs").Label(full.String()).Tooltip(full.String()).Children(func() {
		symbol(icon, heroMetaIcon).Style(s.TextColor(pal.textMuted))
		ui.Text(root).Style(heroText(), s.TextColor(pal.textMuted))
		for i, group := range path {
			if len(path) > 4 && i >= 2 && i < len(path)-2 {
				if i == 2 {
					symbol("right", 13).Style(s.TextColor(pal.textFaint))
					symbol("ellipsis", 15).Style(s.TextColor(pal.textMuted))
				}
				continue
			}
			symbol("right", 13).Style(s.TextColor(pal.textFaint))
			color := pal.textMuted
			if i == len(path)-1 {
				color = pal.text
			}
			ui.Text(group).Style(heroText(), s.TextColor(color))
		}
	})
}
