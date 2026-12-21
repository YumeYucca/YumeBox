// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) startLogs(ctx context.Context, c *controller.Client) {
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		for ctx.Err() == nil {
			_ = c.StreamLogs(ctx, "debug", func(entry model.LogEntry) {
				if ctx.Err() != nil {
					return
				}
				a.update(func() {
					if ctx.Err() != nil {
						return
					}
					list := a.coreLogs.Peek()
					next := make([]model.LogEntry, 0, min(len(list)+1, 300))
					if len(list) >= 300 {
						next = append(next, list[len(list)-299:]...)
					} else {
						next = append(next, list...)
					}
					next = append(next, entry)
					a.coreLogs.Set(next)
				})
			})
			if ctx.Err() != nil {
				return
			}
			timer := time.NewTimer(1500 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}()
}

func (a *workspace) logsPage(pal *palette) {
	if !a.logsEntriesLoaded {
		a.logsEntries = a.core.Events()
		a.logsEntriesLoaded = true
	}
	if len(a.logsEntries) == 0 && len(a.coreLogs.Peek()) == 0 {
		contentColumn(880).Grow(1).MinHeight(0).Children(func() {
			a.emptyStateFill(pal, pal.card, "logs-empty", a.tr("本次会话暂无相关事件"), "")
		})
		return
	}
	scrollArea("运行日志", nil, func() {
		contentColumn(880).Gap(workspaceSectionGap).Children(func() {
			a.eventCard(pal)
			a.coreLogCard(pal)
		})
	}).Grow(1).MinHeight(0)
}

func (a *workspace) coreLogCard(pal *palette) {
	list := a.coreLogs.Get()
	if a.logsPaused {
		list = a.logsFrozen
	}
	query := strings.ToLower(strings.TrimSpace(a.logsQuery))
	workspaceCard(pal).Gap(0).Children(func() {
		ui.Row(appCtx).AlignItems(ui.Center).Gap(8).Wrap().Padding(0, 0, 8, 0).Children(func() {
			workspaceTitle(pal, a.tr("内核日志")).Grow(1)
			searchField("core-log-search", &a.logsQuery, a.tr("搜索日志"), 200)
			popup("core-level", &a.logsLevel, []string{"全部", "debug", "info", "warning", "error"}, func(v string) string {
				if v == "全部" {
					return a.tr("全部")
				}
				return v
			}, 120, pal)
			pauseLabel := a.tr("暂停")
			if a.logsPaused {
				pauseLabel = a.tr("继续")
			}
			pause := actionBtn("core-pause", pauseLabel, pal)
			if pause.Clicked() {
				if a.logsPaused {
					a.logsPaused = false
					a.logsFrozen = nil
				} else {
					a.logsPaused = true
					a.logsFrozen = append([]model.LogEntry(nil), list...)
				}
			}
			clear := actionBtn("core-clear", a.tr("清空"), pal)
			if clear.Clicked() {
				a.logsPaused = false
				a.logsFrozen = nil
				a.coreLogs.Set([]model.LogEntry{})
			}
		})
		shown := 0
		const maxRows = 300
		for i := len(list) - 1; i >= 0 && shown < maxRows; i-- {
			item := list[i]
			if a.logsLevel != "全部" && !strings.EqualFold(item.Level, a.logsLevel) {
				continue
			}
			if query != "" && !strings.Contains(strings.ToLower(item.Level), query) && !strings.Contains(strings.ToLower(item.Message), query) {
				continue
			}
			logLine(pal, item.Level, item.Message, 80)
			shown++
		}
		if shown == 0 {
			a.emptyState(pal, pal.chip, "logs-core-empty", a.tr("本次会话暂无相关事件"), "")
		}
	})
}

func (a *workspace) eventCard(pal *palette) {
	workspaceCard(pal).Gap(0).Children(func() {
		ui.Row(appCtx).AlignItems(ui.Center).Gap(8).Wrap().Padding(0, 0, 8, 0).Children(func() {
			workspaceTitle(pal, a.tr("运行日志")).Grow(1)
			popup("event-filter", &a.logsFilter, []string{"全部", "内核", "配置", "异常"}, a.tr, 110, pal)
			refresh := actionBtn("event-refresh", a.tr("刷新日志"), pal)
			if refresh.Clicked() {
				a.logsEntries = a.core.Events()
			}
			export := actionBtn("event-export", a.tr("导出日志"), pal).Disabled(a.busy.Get())
			if export.Clicked() {
				a.exportEvents(a.logsEntries, a.logsFilter)
			}
		})
		shown := 0
		for i := len(a.logsEntries) - 1; i >= 0 && shown < 12; i-- {
			item := a.logsEntries[i]
			if a.logsFilter != "全部" && item.Kind != a.logsFilter {
				continue
			}
			logLine(pal, item.Time.Format("15:04:05")+" · "+a.tr(item.Kind), item.Message, 142)
			shown++
		}
		if shown == 0 {
			a.emptyState(pal, pal.chip, "logs-events-empty", a.tr("本次会话暂无相关事件"), "")
		}
	})
}

func logLine(pal *palette, meta, message string, metaWidth float32) {
	workspaceRule(pal)
	ui.Row(appCtx).Gap(12).Padding(8, 0).AlignItems(ui.Center).Children(func() {
		ui.Text(appCtx, meta).Width(metaWidth).FontSize(fontPx(12)).TextColor(pal.textMuted).FontFeatures("tnum").SingleLine().Ellipsis("…").Tooltip(meta)
		ui.Text(appCtx, message).FontSize(fontPx(13)).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(message)
	})
}

func (a *workspace) exportEvents(list []engine.Event, filter string) {
	a.run("导出日志", func(ctx context.Context) (completion, error) {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: "导出本次会话事件", DefaultPath: "YumeBox.log"})
		if err != nil || path == "" {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !strings.HasSuffix(path, ".log") {
			path += ".log"
		}
		f, err := os.CreateTemp(filepath.Dir(path), ".yumebox-log-*")
		if err != nil {
			return nil, err
		}
		defer os.Remove(f.Name())
		defer f.Close()
		for _, item := range list {
			if filter != "全部" && filter != item.Kind {
				continue
			}
			if _, err = fmt.Fprintln(f, item.Time.Format("2006-01-02 15:04:05"), item.Kind, item.Message); err != nil {
				return nil, err
			}
		}
		if err = f.Close(); err != nil {
			return nil, err
		}
		if err = os.Rename(f.Name(), path); err != nil {
			return nil, err
		}
		return func() { a.notice.Set("日志已导出") }, nil
	})
}
