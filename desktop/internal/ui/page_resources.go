// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"os"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/infra/geo"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) resourceToolbar(pal *palette, layout ui.Reader[dashboardLayout]) {
	ui.Spacer()
	ui.Row().Key("resource-toolbar").Style(s.NoShrink(true), s.Gap(toolbarGap), s.Align(s.Center)).Children(func() {
		a.toolbarSearch(pal, "resource-search", a.resourceQuery, a.tr("搜索外部资源"), func() float32 {
			return min(280, layout.Get().tools-2*(toolbarH+toolbarGap))
		})
		toolbarAction(pal, "resource-read", "rotate", a.tr("刷新")).OnClick(func() {
			a.geoRev.Update(func(i int) int { return i + 1 })
			if a.client != nil && a.activeJob(providerTask) == nil {
				a.refreshProviders(nil)
			}
		})
		ui.Dynamic(func() {
			var all []providerTarget
			for _, item := range a.providerItems.Get() {
				if target, ok := providerUpdateTarget(item); ok {
					all = append(all, target)
				}
			}
			if len(all) > 0 {
				toolbarAction(pal, "provider-update-all", "download", a.tr("更新全部在线项")).Disabled(a.blocked(providerTask | snapshotTask)).OnClick(func() {
					a.refreshProviders(all)
				})
			}
		})
	})
}

type resourceEntry struct {
	scope                    taskScope
	key, name, badge, detail string
	update, reset            func()
}

type resourceGroup struct {
	icon, title string
	entries     []resourceEntry
}

func (a *workspace) resourcesPage(pal *palette) {
	manager := geo.Manager{Root: a.root, Assets: a.core.Assets}
	files := ui.NewAsync(a.geoRev.Get, func(ctx context.Context, _ int) ([]geoFile, error) {
		var files []geoFile
		for _, name := range geo.Names {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			path, local := manager.Source(name)
			file := geoFile{name: name, local: local}
			if info, err := os.Stat(path); err == nil {
				file.size = formatBytes(info.Size())
			}
			files = append(files, file)
		}
		return files, nil
	})

	scroll := a.scrolls.forPage("外部资源")
	ui.Watch(a.resourceQuery.Get, func(query, prev string) {
		if query != prev {
			scroll.ScrollTo(0, 0)
		}
	})
	ui.Dynamic(func() {
		groups := []resourceGroup{a.geoGroup(manager, files.Get())}
		if items := a.providerItems.Get(); items != nil {
			groups = append(groups, a.providerGroups(items)...)
		}
		ui.DynamicOn(a.resourceQuery.Get, func(query string) {
			visible := filterResources(groups, strings.TrimSpace(query))
			if len(visible) == 0 {
				a.emptyStateFill(pal, pal.card, "resources-empty", emptySceneSearch, a.tr("无结果"), "", func() ui.Element {
					return actionBtn("clear-resource-search", a.tr("清空搜索"), pal).OnClick(func() { a.resourceQuery.Set("") })
				})
				return
			}
			scrollArea("外部资源", scroll, func() {
				ui.Column().Style(s.Padding(pageInset, 0, 0, 0), s.Gap(pageInset)).Children(func() {
					for _, group := range visible {
						a.resourceCard(pal, group)
					}
				})
			})
		})
	})
}

func filterResources(groups []resourceGroup, term string) []resourceGroup {
	if term == "" {
		return groups
	}
	var matches []resourceGroup
	for _, group := range groups {
		if !containsFold(group.title, term) {
			entries := group.entries
			group.entries = nil
			for _, entry := range entries {
				if containsFold(entry.name, term) || containsFold(entry.detail, term) {
					group.entries = append(group.entries, entry)
				}
			}
		}
		if len(group.entries) > 0 {
			matches = append(matches, group)
		}
	}
	return matches
}

func (a *workspace) resourceCard(pal *palette, group resourceGroup) {
	workspaceCard(pal).Key("resources-"+group.icon).Style(s.Padding(0, 16, 4, 16), s.Gap(0)).Children(func() {
		ui.Row().Style(s.MinHeight(max(54, fontPx(42))), s.Padding(0, 4), s.Align(s.Center), s.Gap(10), s.TextColor(pal.text)).Children(func() {
			symbol(group.icon, 20)
			ui.Text(group.title).Style(s.FontSize(fontPx(15.5)), s.FontWeight(600))
			if len(group.entries) == 0 {
				ui.Spacer()
				ui.Text(a.tr("暂无数据")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted))
			}
		})
		// Each column needs half the group padding and room for both Geo actions.
		a.cardGrid(len(group.entries), 16+80+fontPx(248), func(i int) {
			workspaceRule(pal)
			a.resourceRow(pal, group.entries[i])
		})
	})
}

func (a *workspace) resourceRow(pal *palette, entry resourceEntry) {
	ui.Row().Key(entry.key).Style(s.MinWidth(0), s.Padding(12, 0, 12, 4), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(entry.name).Style(s.MinWidth(0), s.FontSize(fontPx(14)), s.FontWeight(600), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				ui.Text(entry.badge).Style(s.NoShrink(true), s.Padding(2, 7), s.Radius(10), s.Background(pal.control),
					s.FontSize(fontPx(11)), s.FontFeatures("tnum"), s.TextColor(pal.text))
			})
			ui.Text(entry.detail).Style(s.MinWidth(0), s.FontSize(fontPx(12)), s.TextColor(pal.textMuted),
				s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
		})
		if entry.reset != nil {
			roundAction(pal, "reset-"+entry.key, "rotate-ccw", a.tr("恢复内置")+" · "+entry.name).Disabled(a.blocked(entry.scope)).OnClick(entry.reset)
		}
		if entry.update != nil {
			roundAction(pal, "update-"+entry.key, "download", a.tr("更新")+" · "+entry.name).Disabled(a.blocked(entry.scope)).OnClick(entry.update)
		}
	})
}

type geoFile struct {
	name, size string
	local      bool
}

func (a *workspace) geoLabel(name string) string {
	switch name {
	case "geoip.metadb":
		return a.tr("GeoIP 数据库")
	case "geosite.dat":
		return a.tr("GeoSite 数据库")
	case "country.mmdb":
		return a.tr("MMDB 数据库")
	case "GeoLite2-ASN.mmdb":
		return a.tr("ASN 数据库")
	}
	return name
}

func (a *workspace) geoGroup(manager geo.Manager, files []geoFile) resourceGroup {
	group := resourceGroup{icon: "globe", title: a.tr("地理数据")}
	for i, file := range files {
		scope := geoTask << i
		source := a.tr("内置")
		entry := resourceEntry{
			scope: scope, key: "geo-" + file.name, name: a.geoLabel(file.name), badge: file.size,
			update: func() { a.changeGeo(scope, manager, file.name, false) },
		}
		if file.local {
			source = a.tr("本地更新")
			entry.reset = func() { a.changeGeo(scope, manager, file.name, true) }
		}
		if file.size == "" {
			entry.badge = a.tr("缺失")
		}
		entry.detail = file.name + " · " + source
		group.entries = append(group.entries, entry)
	}
	return group
}

func (a *workspace) changeGeo(scope taskScope, manager geo.Manager, name string, reset bool) {
	action := "更新"
	if reset {
		action = "恢复内置"
	}
	a.run(scope, a.tr(action)+" · "+name, func(ctx context.Context) (completion, error) {
		var err error
		if reset {
			err = manager.Reset(name)
		} else {
			err = manager.Update(ctx, name)
		}
		if err != nil {
			return nil, err
		}
		return func() {
			a.geoRev.Update(func(i int) int { return i + 1 })
			a.notice.Set(name + " · " + a.tr("重启内核后生效"))
		}, nil
	})
}
