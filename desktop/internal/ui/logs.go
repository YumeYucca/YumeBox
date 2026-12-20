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

func (a *workspace) stopLogs() {
	if a.logCancel != nil {
		a.logCancel()
		a.logCancel = nil
	}
}

func (a *workspace) startLogs(c *controller.Client) {
	ctx, cancel := context.WithCancel(a.background)
	a.logCancel = cancel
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

func (a *workspace) coreLogCard(c *ui.Context, pal *palette) {
	sectionCard(c, pal, ui.Column(c)).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, a.tr("内核日志")).FontSize(17).FontWeight(700).Grow(1)
			level := popup(c, "core-level", &a.logsLevel, []string{"全部", "debug", "info", "warning", "error"}, func(v string) string {
				if v == "全部" {
					return a.tr("全部")
				}
				return v
			}, 120, pal)
			_ = level
			clear := actionBtn(c, "core-clear", a.tr("清空"), pal)
			if clear.Clicked() {
				a.coreLogs.Set([]model.LogEntry{})
			}
		})
		list := a.coreLogs.Get()
		shown := 0
		for i := len(list) - 1; i >= 0 && shown < 12; i-- {
			item := list[i]
			if a.logsLevel != "全部" && !strings.EqualFold(item.Level, a.logsLevel) {
				continue
			}
			ui.Row(c).Gap(10).Children(func() {
				ui.Text(c, item.Level).FontSize(12).TextColor(pal.textMuted)
				ui.Text(c, item.Message).FontSize(13).Grow(1).SingleLine().Ellipsis("…")
			})
			shown++
		}
		if shown == 0 {
			ui.Text(c, a.tr("本次会话暂无相关事件")).FontSize(13).TextColor(pal.textMuted)
		}
	})
}

func (a *workspace) eventCard(c *ui.Context, pal *palette) {
	if !a.logsEntriesLoaded {
		a.logsEntries = a.core.Events()
		a.logsEntriesLoaded = true
	}
	sectionCard(c, pal, ui.Column(c)).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, a.tr("运行日志")).FontSize(17).FontWeight(700).Grow(1)
			popup(c, "event-filter", &a.logsFilter, []string{"全部", "内核", "配置", "异常"}, a.tr, 110, pal)
			refresh := actionBtn(c, "event-refresh", a.tr("刷新日志"), pal)
			if refresh.Clicked() {
				a.logsEntries = a.core.Events()
			}
			export := actionBtn(c, "event-export", a.tr("导出日志"), pal)
			if a.busy.Get() {
				export.Disabled(true)
			}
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
			ui.Row(c).Gap(10).Children(func() {
				ui.Text(c, item.Time.Format("15:04:05")+" · "+a.tr(item.Kind)).FontSize(12).TextColor(pal.textMuted)
				ui.Text(c, item.Message).FontSize(13).Grow(1).SingleLine().Ellipsis("…")
			})
			shown++
		}
		if shown == 0 {
			ui.Text(c, a.tr("本次会话暂无相关事件")).FontSize(13).TextColor(pal.textMuted)
		}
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
