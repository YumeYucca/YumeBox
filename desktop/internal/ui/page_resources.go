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
	"errors"
	"os"
	"slices"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/geo"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"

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
		a.toolbarSearch(pal, "resource-search", a.resourceQuery, a.tr("搜索资源"), func() float32 {
			width := layout.Get().Tools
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
	panel.Resource
	scope  taskScope
	update func()
}

type resourceGroup struct {
	key, title, countLabel string
	failed                 bool
	entries                []resourceEntry
}

func (a *workspace) resourcesPage(pal *palette) {
	manager := a.geo
	files := ui.NewAsync(a.geoRev.Get, func(ctx context.Context, _ int) ([]geoFile, error) {
		if a.browser != nil {
			sizes, err := a.client.GeoSizes(ctx)
			return controllerGeoFiles(sizes, err), nil
		}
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
				file.size = traffic.FormatBytes(info.Size())
			}
			files = append(files, file)
		}
		return files, nil
	})

	scroll := a.scrolls.forPage("资源")
	query := cardSearch(a.resourceQuery, scroll)
	ui.Dynamic(func() {
		groups := []resourceGroup{a.geoGroup(manager, files.Get())}
		if list := a.providerItems.Get(); list.items != nil {
			groups = append(groups, a.providerGroups(pal, list)...)
		}
		ui.DynamicOn(query.Get, func(term string) {
			visible := filterResources(groups, term)
			if len(visible) == 0 {
				a.noCardMatches(pal, "resources", a.resourceQuery)
				return
			}
			ui.DynamicOn(func() bool { return a.paneWidth()-2*tableInset >= fontPx(750) }, func(wide bool) {
				a.resourceTable(pal, scroll, visible, wide)
			})
		})
	})
}

type resourceRow struct {
	group *resourceGroup
	entry *resourceEntry
}

func filterResources(groups []resourceGroup, term string) []resourceRow {
	var rows []resourceRow
	for i := range groups {
		group := &groups[i]
		all := term == "" || containsFold(group.title, term) || containsFold(group.countLabel, term)
		if group.failed && all {
			rows = append(rows, resourceRow{group: group})
		}
		for j := range group.entries {
			entry := &group.entries[j]
			if all || containsFold(entry.Name, term) || containsFold(entry.Detail, term) || containsFold(entry.Vehicle, term) ||
				containsFold(entry.Value, term) || containsFold(entry.Note, term) {
				rows = append(rows, resourceRow{group, entry})
			}
		}
	}
	return rows
}

func (row resourceRow) key() string {
	if row.entry == nil {
		return row.group.key
	}
	return row.entry.Key
}

func (a *workspace) resourceTable(pal *palette, scroll *ui.ScrollState, rows []resourceRow, wide bool) {
	header := max(33, fontPx(28))
	height := header
	if !wide {
		height = max(52, fontPx(46))
	}
	const actionWidth = 30
	st := a.panelStyle(pal)
	name := s.Of(s.Grow(1.3), s.Basis(0), s.MinWidth(0))
	detail := s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
	value := s.Of(s.Width(fontPx(112)), s.NoShrink(true))
	if !wide {
		value = detail
	}
	cell := func(text string) ui.Element {
		if text == "" {
			text = "—"
		}
		return ui.Text(text).Style(s.MinWidth(0), s.Padding(0, 8), s.FontSize(fontPx(13)), s.FontFeatures("tnum"),
			s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
	}
	ui.Row().Style(s.Height(header), s.NoShrink(true), s.Padding(0, tableInset+4), s.Align(s.Center), s.TextColor(pal.textMuted)).Children(func() {
		heading := s.Of(s.FontSize(fontPx(12.5)), s.FontWeight(550))
		cell(a.tr("名称")).Style(name, heading)
		if wide {
			cell(a.tr("类型")).Style(s.Width(fontPx(112)), s.NoShrink(true), heading)
			cell(a.tr("详情")).Style(detail, heading)
		}
		cell(a.tr("大小 / 数量")).Style(value, heading, s.TextAlign(s.End))
		if wide {
			cell(a.tr("来源 / 更新时间")).Style(s.Width(fontPx(174)), s.NoShrink(true), heading, s.TextAlign(s.End))
		}
		ui.Box().Style(s.Width(actionWidth), s.NoShrink(true))
	})
	scrollViewport(scroll, func() ui.Element {
		list := ui.List(func() []resourceRow { return rows }, resourceRow.key, func(row resourceRow, state ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Padding(0, 4), s.Align(s.Center), s.Radius(8), tableRowStyle(pal, state)).Children(func() {
				entry := row.entry
				if entry == nil {
					message := row.group.title + " · " + a.tr("读取失败")
					if a.browser != nil && len(row.group.entries) > 0 {
						message += " · " + a.tr("列表已过期")
					}
					cell(message).Style(name, s.TextColor(pal.danger))
					actionBtn("retry-"+row.group.key, a.tr("重试"), pal).Disabled(a.blocked(providerTask)).
						OnClick(func() { a.refreshProviders(nil) })
					return
				}
				panel.ResourceCells(st, entry.Resource, row.group.title, wide)
				if entry.update != nil {
					roundAction(pal, "update-"+entry.Key, "download", a.tr("更新")+" · "+row.group.title+" · "+entry.Name).
						Style(s.NoShrink(true)).Disabled(a.blocked(entry.scope)).OnClick(entry.update)
				} else {
					ui.Box().Style(s.Width(actionWidth), s.NoShrink(true))
				}
			})
		})
		list.KeepOffset(true).RowHeight(height).RowStyle(s.Padding(0, tableInset))
		return list.Element.Key("resource-list")
	})
}

type geoFile struct {
	name, size, problem string
	runtimeName         string
	local               bool
}

func (a *workspace) geoLabel(name string) string {
	switch name {
	case "geoip.metadb":
		return a.tr("GeoIP 数据库")
	case "geosite.dat":
		return a.tr("GeoSite 数据库")
	case "GeoLite2-ASN.mmdb":
		return a.tr("ASN 数据库")
	}
	return name
}

func (a *workspace) geoGroup(manager geo.Manager, files []geoFile) resourceGroup {
	group := resourceGroup{key: "geo", title: a.tr("地理数据")}
	for i, file := range files {
		scope := geoTask << i
		entry := resourceEntry{
			scope: scope,
			Resource: panel.Resource{
				Key: "geo-" + file.name, Name: a.geoLabel(file.name), Detail: geo.RuntimeName(file.name),
				Value: file.size, Note: a.tr("内置"),
			},
			update: func() { a.updateGeo(scope, manager, file.name) },
		}
		if a.browser != nil {
			entry.Detail = file.runtimeName
			entry.Note = a.tr("内核")
			entry.scope = geoTask
			entry.update = a.confirmGeoUpdate
		}
		if file.local {
			entry.Note = a.tr("本地更新")
		}
		if file.problem != "" {
			entry.Value, entry.Note, entry.Warning = a.tr(file.problem), "", true
		}
		group.entries = append(group.entries, entry)
	}
	return group
}

func (a *workspace) updateGeo(scope taskScope, manager geo.Manager, name string) {
	label := geo.RuntimeName(name)
	a.run(scope, a.tr("更新")+" · "+label, func(ctx context.Context) (completion, error) {
		if err := manager.Update(ctx, name); err != nil {
			return nil, err
		}
		return func() {
			a.geoRev.Update(func(i int) int { return i + 1 })
			a.notice.Set(label + " · " + a.tr("重启内核后生效"))
		}, nil
	})
}

func controllerGeoFiles(sizes map[string]int64, err error) []geoFile {
	files := make([]geoFile, 0, len(geo.Names))
	for _, name := range geo.Names {
		f := geoFile{name: name, runtimeName: geo.RuntimeName(name)}
		if name == "geoip.metadb" {
			for _, candidate := range []string{"country.mmdb", "Country.mmdb", "geoip.dat", "geoip.metadb"} {
				if sizes[candidate] > 0 {
					f.runtimeName = candidate
					break
				}
			}
		}
		switch {
		case err != nil:
			f.problem = "读取失败"
		case sizes == nil:
			f.runtimeName = ""
		case sizes[f.runtimeName] > 0:
			f.size = traffic.FormatBytes(sizes[f.runtimeName])
		default:
			f.problem = "缺失"
		}
		files = append(files, f)
	}
	return files
}

func (a *workspace) confirmGeoUpdate() {
	a.confirm = &confirmation{open: true, title: a.tr("更新地理数据"), detail: a.tr("Mihomo 将一起更新当前配置启用的地理数据库。"), action: a.tr("更新"), run: func() {
		a.run(geoTask, "更新地理数据", func(ctx context.Context) (completion, error) {
			err := a.client.UpdateGeo(ctx)
			return func() { a.geoRev.Update(func(n int) int { return n + 1 }) }, err
		})
	}}
	a.invalidate()
}
