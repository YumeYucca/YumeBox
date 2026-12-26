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
	update            func()
}

type resourceGroup struct {
	key, title, countLabel string
	failed                 bool
	entries                []resourceEntry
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
			groups = append(groups, a.providerGroups(list)...)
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
		if group.failed {
			if all {
				rows = append(rows, resourceRow{group: group})
			}
			continue
		}
		for j := range group.entries {
			entry := &group.entries[j]
			if all || containsFold(entry.name, term) || containsFold(entry.detail, term) || containsFold(entry.vehicle, term) ||
				containsFold(entry.value, term) || containsFold(entry.note, term) {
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
	return row.entry.key
}

func (a *workspace) resourceTable(pal *palette, scroll *ui.ScrollState, rows []resourceRow, wide bool) {
	header := max(33, fontPx(28))
	height := header
	if !wide {
		height = max(52, fontPx(46))
	}
	const actionWidth = 30
	name := s.Of(s.Grow(1.3), s.Basis(0), s.MinWidth(0))
	kind := s.Of(s.Width(fontPx(112)), s.NoShrink(true))
	detail := s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
	value := s.Of(s.Width(fontPx(112)), s.NoShrink(true))
	note := s.Of(s.Width(fontPx(174)), s.NoShrink(true))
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
		cell(a.tr("类型")).Style(kind, heading)
		if wide {
			cell(a.tr("详情")).Style(detail, heading)
		}
		cell(a.tr("大小 / 数量")).Style(value, heading, s.TextAlign(s.End))
		if wide {
			cell(a.tr("来源 / 更新时间")).Style(note, heading, s.TextAlign(s.End))
		}
		ui.Box().Style(s.Width(actionWidth), s.NoShrink(true))
	})
	scrollViewport(scroll, func() ui.Element {
		list := ui.List(func() []resourceRow { return rows }, resourceRow.key, func(row resourceRow, state ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Padding(0, 4), s.Align(s.Center), s.Radius(8), tableRowStyle(pal, state)).Children(func() {
				entry := row.entry
				if entry == nil {
					cell(row.group.title+" · "+a.tr("读取失败")).Style(name, s.TextColor(pal.danger))
					actionBtn("retry-"+row.group.key, a.tr("重试"), pal).Disabled(a.blocked(providerTask)).
						OnClick(func() { a.refreshProviders(nil) })
					return
				}
				color := pal.text
				if entry.warning {
					color = pal.danger
				}
				if wide {
					cell(entry.name).Style(name)
					cell(row.group.title).Style(kind)
					cell(entry.detail).Style(detail)
					cell(entry.value).Style(value, s.TextAlign(s.End), s.TextColor(color))
					cell(entry.note).Style(note, s.TextAlign(s.End))
				} else {
					secondary := s.Of(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
					ui.Column().Style(name, s.Gap(2)).Children(func() {
						cell(entry.name)
						cell(entry.detail).Style(secondary)
					})
					cell(row.group.title).Style(kind)
					ui.Column().Style(value, s.Gap(2)).Children(func() {
						cell(entry.value).Style(s.TextAlign(s.End), s.TextColor(color))
						cell(entry.note).Style(secondary, s.TextAlign(s.End))
					})
				}
				if entry.update != nil {
					roundAction(pal, "update-"+entry.key, "download", a.tr("更新")+" · "+entry.name).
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
			scope: scope, key: "geo-" + file.name, name: a.geoLabel(file.name), detail: geo.RuntimeName(file.name),
			value: file.size, note: a.tr("内置"),
			update: func() { a.updateGeo(scope, manager, file.name) },
		}
		if file.local {
			entry.note = a.tr("本地更新")
		}
		if file.problem != "" {
			entry.value, entry.note, entry.warning = a.tr(file.problem), "", true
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
