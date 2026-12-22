// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/infra/geo"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) resourceToolbar(pal *palette, layout ui.Reader[dashboardLayout]) {
	targets := ui.NewMemoFunc(func() []providerTarget {
		list := a.providerItems.Get()
		if list.proxiesFailed || list.rulesFailed {
			return nil
		}
		var all []providerTarget
		for _, item := range list.items {
			if target, ok := providerUpdateTarget(item); ok {
				all = append(all, target)
			}
		}
		return all
	}, slices.Equal)
	canUpdate := func() bool { return len(targets.Get()) > 0 }
	ui.Spacer()
	ui.Row().Key("resource-toolbar").Style(s.NoShrink(true), s.Gap(toolbarGap), s.Align(s.Center)).Children(func() {
		a.toolbarSearch(pal, "resource-search", a.resourceQuery, a.tr("搜索外部资源"), func() float32 {
			width := layout.Get().tools
			if canUpdate() {
				width -= toolbarH + toolbarGap
			}
			return min(280, width)
		})
		ui.Show(canUpdate, func() {
			toolbarAction(pal, "provider-update-all", "download", a.tr("更新全部在线集合")).Disabled(a.blocked(providerTask | snapshotTask)).OnClick(func() {
				a.refreshProviders(targets.Peek())
			})
		})
	})
}

type resourceEntry struct {
	scope             taskScope
	key, name, detail string
	vehicle           string
	value, note       string
	warning           bool
	update, reset     func()
}

type resourceGroup struct {
	icon, title  string
	grid, failed bool
	entries      []resourceEntry
}

func (a *workspace) resourcesPage(pal *palette) {
	manager := a.geo
	files := ui.NewAsync(a.geoRev.Get, func(ctx context.Context, _ int) ([]geoFile, error) {
		var files []geoFile
		for _, name := range geo.Names {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			path, local := manager.Source(name)
			file := geoFile{name: name, local: local}
			info, err := os.Stat(path)
			switch {
			case errors.Is(err, os.ErrNotExist):
				file.problem = "缺失"
			case err != nil || !info.Mode().IsRegular() || info.Size() == 0:
				file.problem = "不可用"
			default:
				file.size = formatBytes(info.Size())
			}
			file.canReset = local && manager.CanReset(name)
			files = append(files, file)
		}
		return files, nil
	})

	scroll := a.scrolls.forPage("外部资源")
	query := ui.NewMemo(func() string { return strings.TrimSpace(a.resourceQuery.Get()) })
	initial := true
	ui.Watch(query.Get, func(_, _ string) {
		if !initial {
			scroll.ScrollTo(0, 0)
		}
		initial = false
	})
	ui.Dynamic(func() {
		groups := []resourceGroup{a.geoGroup(manager, files.Get())}
		if list := a.providerItems.Get(); list.items != nil {
			groups = append(groups, a.providerGroups(list)...)
		}
		ui.DynamicOn(query.Get, func(term string) {
			visible := filterResources(groups, term)
			if len(visible) == 0 {
				a.emptyStateFill(pal, pal.card, "resources-empty", emptySceneSearch, a.tr("无结果"), "", func() ui.Element {
					return actionBtn("clear-resource-search", a.tr("清空搜索"), pal).OnClick(func() { a.resourceQuery.Set("") })
				})
				return
			}
			scrollArea("外部资源", scroll, func() {
				ui.Column().Style(s.Padding(pageInset, 0, 0, 0), s.Gap(workspaceSectionGap)).Children(func() {
					for _, group := range visible {
						a.resourceSection(pal, group)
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
		if containsFold(group.title, term) {
			matches = append(matches, group)
			continue
		}
		entries := group.entries
		group.entries = nil
		for _, entry := range entries {
			if containsFold(entry.name, term) || containsFold(entry.detail, term) || containsFold(entry.vehicle, term) ||
				containsFold(entry.value, term) || containsFold(entry.note, term) {
				group.entries = append(group.entries, entry)
			}
		}
		if len(group.entries) > 0 {
			matches = append(matches, group)
		}
	}
	return matches
}

func (a *workspace) resourceSection(pal *palette, group resourceGroup) {
	ui.Column().Key("resources-" + group.icon).Style(s.Gap(workspaceCardGap)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(9), s.Padding(0, 4), s.TextColor(pal.text)).Children(func() {
			symbol(group.icon, 19)
			ui.Text(group.title).Style(s.FontSize(fontPx(16)), s.FontWeight(650))
			if len(group.entries) > 0 {
				ui.Text(strconv.Itoa(len(group.entries))).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.FontFeatures("tnum"))
			}
		})
		if group.grid {
			a.cardGrid(len(group.entries), 116+fontPx(302), func(i int) {
				workspaceCard(pal).Style(s.Padding(0, 18)).Children(func() {
					a.resourceRow(pal, group.entries[i])
				})
			})
			return
		}
		workspaceCard(pal).Style(s.Padding(0, 20), s.Gap(0)).Children(func() {
			if len(group.entries) == 0 {
				ui.Row().Style(s.Padding(18, 0), s.Align(s.Center), s.Gap(12)).Children(func() {
					if !group.failed {
						ui.Text(a.tr("暂无数据")).Style(s.FontSize(fontPx(14)), s.TextColor(pal.textMuted))
						return
					}
					ui.Text(a.tr("读取失败")).Style(s.FontSize(fontPx(14)), s.TextColor(pal.danger))
					actionBtn("retry-"+group.icon, a.tr("重试"), pal).Disabled(a.blocked(providerTask)).
						OnClick(func() { a.refreshProviders(nil) })
				})
			}
			for i, entry := range group.entries {
				if i > 0 {
					workspaceRule(pal)
				}
				a.resourceRow(pal, entry)
			}
		})
	})
}

func (a *workspace) resourceRow(pal *palette, entry resourceEntry) {
	ui.Row().Key(entry.key).Style(s.MinWidth(0), s.Padding(18, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6)).Children(func() {
			ui.Text(entry.name).Style(s.MinWidth(0), s.FontSize(fontPx(15)), s.FontWeight(600),
				s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			if entry.detail != "" {
				ui.Text(entry.detail).Style(s.MinWidth(0), s.FontSize(fontPx(13)), s.TextColor(pal.textMuted),
					s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			}
		})
		ui.Column().Style(s.NoShrink(true), s.MaxWidth(s.Percent(45)), s.Gap(6), s.Align(s.End), s.FontFeatures("tnum")).Children(func() {
			color := pal.text
			if entry.warning {
				color = pal.danger
			}
			ui.Text(entry.value).Style(s.FontSize(fontPx(14)), s.FontWeight(550), s.TextColor(color))
			if entry.note != "" {
				note := ui.Row().Style(s.Align(s.Center), s.Gap(5), s.MinWidth(0), s.TextColor(pal.textMuted))
				note.Children(func() {
					if entry.vehicle != "" {
						symbol("clock", 13)
						note.Tooltip(a.tr("更新时间") + " · " + entry.note)
					}
					ui.Text(entry.note).Style(s.FontSize(fontPx(12.5)), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				})
			}
		})
		// Reserve the update slot for file and inline providers too.
		ui.Row().Style(s.NoShrink(true), s.MinWidth(34), s.Gap(8)).Children(func() {
			action := func(key, icon, label string, run func()) {
				roundAction(pal, key+entry.key, icon, a.tr(label)+" · "+entry.name).
					Style(s.Width(34), s.Height(34), s.Radius(17), s.Background(pal.card)).
					Disabled(a.blocked(entry.scope)).OnClick(run)
			}
			if entry.reset != nil {
				action("reset-", "rotate-ccw", "恢复内置", entry.reset)
			}
			if entry.update != nil {
				action("update-", "download", "更新", entry.update)
			}
		})
	})
}

type geoFile struct {
	name, size, problem string
	local, canReset     bool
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
	group := resourceGroup{icon: "globe", title: a.tr("地理数据"), grid: true}
	for i, file := range files {
		scope := geoTask << i
		entry := resourceEntry{
			scope: scope, key: "geo-" + file.name, name: a.geoLabel(file.name), detail: file.name,
			value: file.size, note: a.tr("内置"),
			update: func() { a.changeGeo(scope, manager, file.name, false) },
		}
		if file.local {
			entry.note = a.tr("本地更新")
		}
		if file.canReset {
			entry.reset = func() { a.changeGeo(scope, manager, file.name, true) }
		}
		if file.problem != "" {
			entry.value, entry.note, entry.warning = a.tr(file.problem), "", true
		}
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
