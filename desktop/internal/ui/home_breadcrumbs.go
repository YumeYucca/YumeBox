// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func homePolicyPath(snap *proxy.Snapshot, route homeRoute) []string {
	if route.mode == "direct" {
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
	return path
}

func heroLabel(label string, color s.Color) {
	ui.Text(label).Style(s.FontSize(fontPx(15)), s.FontWeight(500), s.TextColor(color), s.MinWidth(0),
		s.SingleLine(true), s.Ellipsis("…"))
}

func homeBreadcrumbs(pal *palette, icon, root string, path []string, height float32) {
	var full strings.Builder
	full.WriteString(root)
	for i, group := range path {
		path[i] = proxyGroupLabel(group)
		full.WriteString(" › ")
		full.WriteString(path[i])
	}
	gap := float32(7)
	if len(path) >= 4 {
		gap = 4
	}
	ui.Row().Key("home-breadcrumbs").Label(full.String()).Tooltip(full.String()).Style(
		s.MaxWidth(s.Fill), s.MinWidth(0), s.Height(height), s.MarginTop(20), s.Padding(4, 10),
		s.Gap(gap), s.Align(s.Center),
	).Children(func() {
		symbol(icon, 17).Style(s.TextColor(pal.textMuted))
		heroLabel(root, pal.textMuted)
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
			heroLabel(group, color)
		}
	})
}
