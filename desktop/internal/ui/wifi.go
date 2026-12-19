// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/automation"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type networkWatch struct {
	monitor automation.Monitor
	next    time.Time
	pending bool
	status  *ui.Signal[string]
}

func (a *workspace) resetWatch() {
	a.watch.monitor = automation.Monitor{}
	a.watch.next = time.Time{}
	a.watch.status.Set("")
}

func (a *workspace) checkNetwork(now time.Time) {
	policy := a.wifi.Peek()
	if !policy.Enabled || a.remote.Peek() || a.watch.pending || now.Before(a.watch.next) || a.form.Peek() != nil {
		return
	}
	a.watch.next = now.Add(1800 * time.Millisecond)
	a.watch.pending = true
	gen := a.changed
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		ctx, cancel := context.WithTimeout(a.background, 3*time.Second)
		defer cancel()
		ssid, err := automation.Current(ctx)
		if a.background.Err() != nil {
			return
		}
		a.window.Post(func() {
			a.watch.pending = false
			if gen != a.changed || policy != a.wifi.Peek() || a.remote.Peek() || a.busy.Peek() || a.form.Peek() != nil || a.background.Err() != nil {
				return
			}
			if err != nil {
				a.watch.status.Set(err.Error())
				return
			}
			label := a.tr("当前网络") + " · " + ssid
			if ssid == "" {
				label = a.tr("Wi-Fi 已断开")
			}
			a.watch.status.Set(label)
			if a.watch.monitor.Observe(time.Now(), ssid) {
				a.applyNetwork(policy.Match(ssid))
			}
		})
	}()
}

func (a *workspace) applyNetwork(rule automation.Rule) {
	if a.remote.Peek() || a.busy.Peek() || a.form.Peek() != nil {
		return
	}
	state := a.local.Peek()
	if rule.Action == automation.Stop {
		a.restartAt = time.Time{}
		if state.Phase == engine.Running && !state.Preview {
			a.stop()
		}
		return
	}
	if rule.Action != automation.Start {
		return
	}
	next := *a.library.Peek()
	if rule.Profile != "" {
		next.Active = rule.Profile
	}
	p, ok := next.Current()
	if !ok || p.Encrypted() && a.keys[p.ID] == "" {
		a.problem.Set("Wi-Fi 自动化需要可用配置及解密密钥")
		return
	}
	if state.Phase == engine.Running && !state.Preview && state.ProfileID == p.ID {
		return
	}
	a.restartAt = time.Time{}
	cfg := a.cfg.Peek()
	key := a.keys[p.ID]
	prev, _ := a.library.Peek().Current()
	oldKey := a.keys[prev.ID]
	a.run("应用 Wi-Fi 规则", func(ctx context.Context) (completion, error) {
		publish, err := a.launch(ctx, p, key, cfg, false)
		if err != nil {
			return publish, err
		}
		if next.Active != prev.ID {
			if err = next.Save(a.db); err != nil {
				if state.Phase == engine.Running {
					undo, restoreErr := a.launch(a.background, prev, oldKey, cfg, state.Preview)
					return undo, errors.Join(err, restoreErr)
				}
				stopErr := a.core.Stop()
				idle := a.core.Snapshot()
				return func() { a.bind(nil, nil, idle, false) }, errors.Join(err, stopErr)
			}
		}
		return func() { publish(); a.library.Set(&next); a.notice.Set("已应用 Wi-Fi 规则") }, nil
	})
}

func (a *workspace) wifiCard() {
	ui.Column().Style(card).Children(func() {
		ui.Text(a.tr("Wi-Fi 自动化")).Style(sectionTitle)
		if !automation.Available() {
			ui.Text(a.tr("需要 Linux NetworkManager 和 nmcli")).Style(muted)
			return
		}
		ui.Text(a.watch.status.Get).Style(muted)
		ui.DynamicOn(a.wifi.Get, func(saved *automation.Policy) {
			enabled := ui.NewSignal(saved.Enabled)
			ui.Switch(enabled, a.tr("启用自动化 · 控制远端时暂停"))
			choices := []string{""}
			lib := a.library.Peek()
			for _, p := range lib.Profiles {
				choices = append(choices, p.ID)
			}
			title := func(id string) string {
				if id == "" {
					return a.tr("当前配置")
				}
				if p, ok := lib.Find(id); ok {
					return p.Name
				}
				return a.tr("配置已失效")
			}
			labels := map[string]string{"Start": "启动", "Stop": "停止", "Keep": "保持"}
			label := func(id string) string { return a.tr(labels[id]) }
			rules := ui.NewSignal(&saved.Rules)
			ssid := ui.NewSignal("")
			act := ui.NewSignal("Start")
			target := ui.NewSignal("")
			ui.DynamicOn(rules.Get, func(list *[]automation.Rule) {
				for i, r := range *list {
					ui.Row().Style(row).Children(func() {
						ui.Text(r.SSID).Style(stretch, s.SingleLine(true))
						ui.Text(label(string(r.Action))).Style(muted)
						if r.Action == automation.Start {
							ui.Text(title(r.Profile)).Style(stretch, s.SingleLine(true))
						}
						action(a.tr("编辑"), func() { ssid.Set(r.SSID); act.Set(string(r.Action)); target.Set(r.Profile) })
						action(a.tr("移除"), func() { next := slices.Delete(slices.Clone(*list), i, i+1); rules.Set(&next) })
					})
				}
			})
			ui.Row().Style(row).Children(func() {
				ui.TextInput(ssid).Placeholder(a.tr("Wi-Fi 名称")).Style(stretch)
				ui.SelectNamed(act, []string{"Start", "Stop"}, label).Style(s.Width(95))
				ui.SelectNamed(target, choices, title).Style(stretch).Disabled(func() bool { return act.Get() != "Start" })
				action(a.tr("添加或更新"), func() {
					if ssid.Peek() == "" {
						a.problem.Set("请输入 Wi-Fi 名称")
						return
					}
					next := slices.Clone(*rules.Peek())
					r := automation.Rule{SSID: ssid.Peek(), Action: automation.Action(act.Peek())}
					if r.Action == automation.Start {
						r.Profile = target.Peek()
					}
					i := slices.IndexFunc(next, func(v automation.Rule) bool { return v.SSID == r.SSID })
					if i < 0 {
						next = append(next, r)
					} else {
						next[i] = r
					}
					rules.Set(&next)
					ssid.Set("")
				})
			})
			fallback := func(name string, initial automation.Action, id string) func() (automation.Action, string) {
				mode := ui.NewSignal(string(initial))
				profile := ui.NewSignal(id)
				ui.Row().Style(row).Children(func() {
					ui.Text(a.tr(name)).Style(s.Width(120))
					ui.SelectNamed(mode, []string{"Keep", "Start", "Stop"}, label).Style(s.Width(95))
					ui.SelectNamed(profile, choices, title).Style(stretch).Disabled(func() bool { return mode.Get() != "Start" })
				})
				return func() (automation.Action, string) { return automation.Action(mode.Peek()), profile.Peek() }
			}
			other := fallback("其他 Wi-Fi", saved.Other, saved.OtherProfile)
			offline := fallback("断开 Wi-Fi", saved.Offline, saved.OfflineProfile)
			action(a.tr("保存自动化规则"), func() {
				policy := automation.Policy{Enabled: enabled.Peek(), Rules: slices.Clone(*rules.Peek())}
				policy.Other, policy.OtherProfile = other()
				policy.Offline, policy.OfflineProfile = offline()
				if err := policy.Validate(); err != nil {
					a.problem.Set(err.Error())
					return
				}
				a.run("保存自动化", func(context.Context) (completion, error) {
					if err := a.db.Save("wifi", policy); err != nil {
						return nil, err
					}
					return func() { a.wifi.Set(&policy); a.resetWatch(); a.notice.Set("自动化规则已保存") }, nil
				})
			}).Disabled(a.busy)
		})
	})
}
