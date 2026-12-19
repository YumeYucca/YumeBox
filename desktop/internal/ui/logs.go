// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) eventCard() {
	filter := ui.NewSignal("全部")
	records := a.core.Events()
	entries := ui.NewSignal(&records)
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(a.tr("运行日志")).Style(sectionTitle, stretch)
			ui.SelectNamed(filter, []string{"全部", "内核", "配置", "异常"}, a.tr)
			action(a.tr("刷新日志"), func() { updated := a.core.Events(); entries.Set(&updated) })
			action(a.tr("导出日志"), func() { a.exportEvents(*entries.Peek(), filter.Peek()) }).Disabled(a.busy)
		})
		ui.Dynamic(func() {
			list := *entries.Get()
			kind := filter.Get()
			shown := 0
			for i := len(list) - 1; i >= 0 && shown < 12; i-- {
				item := list[i]
				if kind != "全部" && item.Kind != kind {
					continue
				}
				line(item.Time.Format("15:04:05")+" · "+a.tr(item.Kind), item.Message)
				shown++
			}
			if shown == 0 {
				ui.Text(a.tr("本次会话暂无相关事件")).Style(muted)
			}
		})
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
