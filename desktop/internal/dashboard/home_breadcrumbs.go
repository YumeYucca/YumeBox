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

package dashboard

import (
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Source struct {
	Icon, Label string
	Configured  bool
}

func homePolicyPath(snap *proxy.Snapshot, route Route) []string {
	if snap == nil || route.Mode == "direct" {
		return nil
	}
	var path []string
	for name := route.Group; name != ""; {
		group := snap.Proxies[name]
		if group.All == nil || slices.Contains(path, name) {
			break
		}
		path = append(path, name)
		name = group.Now
	}
	for i, group := range path {
		path[i] = GroupLabel(group)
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

func (a *Home) heroBreadcrumbs(pal *Palette, metaRow s.Attr, source ui.Reader[Source], route ui.Reader[Route]) {
	path := ui.NewMemoFunc(func() []string { return homePolicyPath(a.Data.Get(), route.Get()) }, slices.Equal)
	ui.Dynamic(func() {
		root := source.Get()
		row := ui.Row().Style(metaRow, s.MarginTop(20), homeFade)
		if root.Icon == "folder" && a.Configure != nil {
			row.Role(ui.RoleButton).Focusable().Label(root.Label).OnClick(a.Configure)
		}
		if !root.Configured {
			row.Children(func() {
				Symbol(root.Icon, heroMetaIcon).Style(s.TextColor(pal.TextMuted))
				ui.Text(root.Label).Style(heroText(), s.TextColor(pal.TextMuted)).TooltipTruncated()
			})
			return
		}
		if a.Data.Get() == nil && a.Problem != nil {
			if errText := a.Problem(); errText != "" {
				msg := a.Tr(errText)
				row.Children(func() {
					ui.ButtonBase().Key("home-controller-error").Label(msg).Tooltip(msg).Style(
						s.Align(s.Center), s.Gap(heroMetaGap), s.MinWidth(0), s.Radius(8), s.Padding(2, 6, 2, 0),
						s.TextColor(pal.Danger), s.Hover(s.Background(pal.RowHover)), s.Pressed(s.Background(pal.RowPressed)),
					).OnClick(func() { a.Configure() }).Children(func() {
						Symbol(root.Icon, heroMetaIcon).Style(s.TextColor(pal.Danger), s.NoShrink(true))
						ui.Text(msg).Style(heroText(), s.TextColor(pal.Danger)).TooltipTruncated()
					})
				})
				return
			}
		}
		homeBreadcrumbs(row, pal, root.Icon, root.Label, path.Get())
	})
}

func homeBreadcrumbs(row ui.Element, pal *Palette, icon, root string, path []string) {
	var full strings.Builder
	full.WriteString(root)
	for _, group := range path {
		full.WriteString(" › ")
		full.WriteString(group)
	}
	row.Key("home-breadcrumbs").Label(full.String()).Tooltip(full.String()).Children(func() {
		Symbol(icon, heroMetaIcon).Style(s.TextColor(pal.TextMuted))
		ui.Text(root).Style(heroText(), s.TextColor(pal.TextMuted))
		for i, group := range path {
			if len(path) > 4 && i >= 2 && i < len(path)-2 {
				if i == 2 {
					Symbol("right", 13).Style(s.TextColor(pal.TextFaint))
					Symbol("ellipsis", 15).Style(s.TextColor(pal.TextMuted))
				}
				continue
			}
			Symbol("right", 13).Style(s.TextColor(pal.TextFaint))
			color := pal.TextMuted
			if i == len(path)-1 {
				color = pal.Text
			}
			ui.Text(group).Style(heroText(), s.TextColor(color))
		}
	})
}
