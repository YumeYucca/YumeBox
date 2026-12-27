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

// Package pages hosts YumeBox's browser UI without the native desktop services.
package pages

import (
	"log"
	"strconv"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/locale"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	desktop "github.com/YumeYucca/YumeBox/desktop/internal/ui"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// scripts/dashboard.py links the same version name and code as the native app.
var buildVersion = "dev"

func Run(platform, endpoint string, management *Router) {
	mygo.App.SetName("YumeBox · " + platform)
	mygo.App.SetVersion(buildVersion)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   mygo.App.Name(),
			Content: ui.View(func() { page(platform, endpoint, management) }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

var (
	row     = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Wrap(true))
	heading = s.Of(s.FontWeight(650), s.FontSize(16))
	muted   = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
)

func page(platform, endpoint string, management *Router) {
	pageWithLanguage(platform, endpoint, management, browserLanguage(platform))
}

func pageWithLanguage(platform, endpoint string, management *Router, language panelLanguage) {
	pageWithStore(platform, endpoint, management, language, browserControllerStore)
}

type controllerStore struct {
	load func(func(address, secret string, reconnect bool))
	save func(address, secret string, reconnect bool)
}

var browserControllerStore controllerStore

func panelAbout(pal *dashboard.Palette, tr func(string) string, inset func() float32) {
	dashboard.SettingsGroupWithInset(pal, tr("关于"), "", inset, func() {
		dashboard.SettingRow(pal, false, mygo.App.Name(), "", func() {
			ui.Text(tr("版本")+" "+mygo.App.Version()).Selectable().Style(muted, s.MaxWidth(s.Fill))
		})
		desktop.AboutLinks(tr)
	})
}

func pageWithStore(platform, endpoint string, management *Router, language panelLanguage, store controllerStore) {
	ui.Current().SetThemes(dashboard.Colors(false).Theme(), dashboard.Colors(true).Theme())
	tr := func(k string) string {
		if management != nil && k == "请先启动内核、预览节点或连接远程控制器" {
			k = "请先启动内核"
		}
		return locale.Text(language.code(), k)
	}
	var router *routerView
	web := management == nil && platform == "Web"
	initial := "首页"
	if web {
		initial = "设置"
	}
	pageName := ui.NewSignal(initial)
	showLogs := ui.NewSignal(panelPref(platform, "showLogs") == "true")
	address, secret := ui.NewSignal(endpoint), ui.NewSignal("")
	var restorePending, restored bool
	var savedAddress, sessionKey string
	current := ui.NewSignal[*session](nil)
	invalid := ui.NewSignal("")
	busy := func() bool {
		a := current.Get()
		return a != nil && (a.busy.Get() || a.monitor.Busy())
	}
	controllerProblem := func() string {
		if a := current.Get(); a != nil {
			return controller.Message(a.err.Get(), tr)
		}
		return tr(invalid.Get())
	}
	problem := func() (string, func()) {
		if router != nil {
			// Profile dialogs already display their own validation errors.
			if router.editor.Get() != nil {
				return "", nil
			}
			if msg := router.failure.Get(); msg != "" {
				return tr(msg), func() {
					if router.failure.Peek() == msg {
						router.failure.Set("")
					}
				}
			}
		}
		msg := controllerProblem()
		if msg == "" {
			return "", nil
		}
		session := current.Peek()
		return msg, func() {
			if current.Peek() != session || controllerProblem() != msg {
				return
			}
			if session != nil {
				session.err.Set(nil)
			} else {
				invalid.Set("")
			}
		}
	}
	cancel := func() {
		if a := current.Peek(); a != nil {
			a.cancel()
			current.Set(nil)
		}
	}
	ui.OnCleanup(func() {
		restorePending = false
		cancel()
	})
	disconnect := func() {
		restorePending, restored = false, false
		cancel()
		sessionKey = ""
		secret.Set("")
		invalid.Set("")
		if web {
			pageName.Set("设置")
			if savedAddress != "" && store.save != nil {
				store.save(savedAddress, "", false)
				savedAddress = ""
			}
		}
	}
	connect := func() {
		restorePending = false
		if busy() {
			return
		}
		cancel()
		var client *controller.Client
		var err error
		if management != nil {
			client, err = controller.NewLuCI(management.Endpoint, management.Token)
		} else {
			client, err = controller.New(address.Peek(), secret.Peek())
		}
		if err != nil {
			invalid.Set(err.Error())
			return
		}
		a := newSession(client)
		if web {
			sessionKey = secret.Peek()
			a.lost = func(err error) {
				if current.Peek() != a {
					return
				}
				cancel()
				secret.Set(sessionKey)
				invalid.Set(err.Error())
				pageName.Set("设置")
			}
		}
		a.language = language.code()
		a.mount(pageName)
		current.Set(a)
		a.refresh(nil)
	}
	if management != nil {
		router = newRouter(management, tr, func(action string, running bool) {
			if a := current.Peek(); (action == "save" || action == "override_save") && running && a != nil && a.data.Peek() != nil {
				// Preserve the active input, scroll positions and live monitor on reload.
				a.refresh(nil)
				return
			}
			cancel()
			if running {
				connect()
			}
		})
	}
	online := ui.NewMemo(func() bool {
		a := current.Get()
		return a != nil && a.data.Get() != nil
	})

	ui.Watch(controllerProblem, func(msg, _ string) {
		if router == nil && msg != "" && !online.Get() {
			pageName.Set("设置")
		}
	})
	ui.Watch(online.Get, func(ready, _ bool) {
		if ready {
			// Refreshing an existing login must not rotate its stored key
			// or re-enable it after a disconnect in another tab.
			if web && !restored && store.save != nil {
				savedAddress = current.Peek().client.Endpoint()
				store.save(savedAddress, sessionKey, true)
				restored = true
			}
			secret.Set("")
			if router == nil {
				pageName.Set("首页")
			}
			go current.Peek().poll(ui.Current())
		}
	})
	configure := func() {
		if router != nil {
			pageName.Set("配置")
		} else {
			pageName.Set("设置")
		}
	}
	confirmed := ui.NewMemo(func() *session {
		if online.Get() {
			return current.Get()
		}
		return nil
	})
	data := ui.NewMemo(func() *proxy.Snapshot {
		if a := confirmed.Get(); a != nil {
			return a.data.Get()
		}
		return nil
	})
	empty := new(traffic.Metrics)
	metrics := ui.NewMemo(func() *traffic.Metrics {
		if a := confirmed.Get(); a != nil {
			return a.metrics.Get()
		}
		return empty
	})
	pal := dashboard.Colors(ui.Current().Theme().Dark)

	home := dashboard.Home{
		Platform: platform, Tr: tr, PaneWidth: dashboard.PaneWidth, Online: online.Get, Configure: configure, Problem: controllerProblem, Data: data, Metrics: metrics,
		Route: func() dashboard.Route {
			if a := confirmed.Get(); a != nil {
				return dashboard.CurrentRoute(data.Get(), a.group.Get())
			}
			return dashboard.Route{}
		},
		Source: func() dashboard.Source {
			if router != nil {
				st := router.state.Get()
				label := "Mihomo Alpha"
				if active, ok := router.library().Current(); ok {
					label = active.Name
				}
				if !st.Configured {
					label = tr("请先导入配置")
				}
				return dashboard.Source{Icon: "folder", Label: label, Configured: st.Configured}
			}
			label := address.Get()
			if a := confirmed.Get(); a != nil {
				label = a.client.Endpoint()
			} else if busy() {
				label = tr("正在连接…")
			}
			return dashboard.Source{Icon: "server", Label: label, Configured: true}
		},
		LastChecks: ui.NewSignal(dashboard.History{}), HideExit: ui.NewSignal(true),
		CheckRev: ui.NewSignal(dashboard.Revisions{}), NodeRev: ui.NewSignal(0), HomeDelay: ui.NewSignal[*int](nil),
	}
	homeView := home.Mount(pal)
	if bindExitPrivacy != nil {
		bindExitPrivacy(platform, home.HideExit)
	}
	watchChecks(&home, confirmed)
	settings := func() {
		settingsColumn(func(inset func() float32, _ s.Attr) {
			label := tr("显示日志页面")
			dashboard.SettingsGroupWithInset(pal, "", "", inset, func() {
				dashboard.SettingRow(pal, false, label, "", func() {
					desktop.SettingSwitch("show-logs", label, showLogs.Get, func(on bool) {
						showLogs.Set(on)
						savePanelPref(platform, "showLogs", strconv.FormatBool(on))
					})
				})
			})
		})
		if router != nil {
			router.settings(pal, language, false)
			return
		}
		settingsColumn(func(inset func() float32, field s.Attr) {
			language.picker(pal, inset, field)
			controllerCards(pal, tr, inset, address, secret, online, busy, connect, disconnect, func() {
				restorePending, restored = false, false
			})
			panelAbout(pal, tr, inset)
		})
	}
	tabs := dashboard.Tabs{Tr: tr}
	view := desktop.Dashboard{
		Page: pageName, Tr: tr, Home: homeView, Settings: settings, Problem: problem,
		ShowLogs: showLogs.Get,
		Browser: func() *desktop.Browser {
			if a := confirmed.Get(); a != nil {
				return a.monitor
			}
			return nil
		},
		HomeTools: func(layout ui.Reader[dashboard.Layout]) {
			setMode := func(mode string) {
				if a := confirmed.Peek(); a != nil {
					a.setMode(mode)
				}
			}
			tabs.HomeToolbar(pal, data.Get, busy, setMode, func() {
				if router != nil {
					router.toolbar(pal, layout, configure, func() string {
						if snap := data.Get(); snap != nil {
							return snap.Mode
						}
						return ""
					}, setMode)
					return
				}
				controllerActions(pal, tr, layout, online, busy, configure, disconnect)
			})
		},
	}
	if router != nil {
		view.Overrides = func() {
			doc := dashboard.Document(router.savedOverride.Peek(), "override.yaml")
			ui.Watch(router.savedOverride.Get, func(value, _ string) {
				if doc.Buffer.String() != value {
					doc.Buffer.Reset(value)
				}
			})
			desktop.OverrideEditor(pal, tr, doc, "保存后自动应用到路由器配置。", func() bool {
				return router.locked() || !router.state.Get().Writable
			}, func(patch string) {
				if patch == router.savedOverride.Peek() {
					if doc.Buffer.String() != patch {
						doc.Buffer.Reset(patch)
					}
					return
				}
				if err := override.Validate(patch); err != nil {
					router.failure.Set(err.Error())
					return
				}
				router.execute("override_save", Settings{Content: patch, PreviousOverride: router.savedOverride.Peek()})
			}, nil)
		}
		view.SettingsRight = func() { router.settings(pal, language, true) }
		view.ProfileTools = func(layout ui.Reader[dashboard.Layout]) { router.profileToolbar(pal, tr, layout) }
		view.Profiles = func() dashboard.Profiles { return router.profiles(pal, tr) }
		view.Offline = func(page string) { router.offline(pal, page, configure) }
	} else {
		view.Overrides = webOverridePage(pal, tr, confirmed.Get, busy)
		var empty dashboard.EmptyStates
		view.Offline = func(page string) {
			empty.Fill(pal, pal.Card, page, dashboard.EmptySceneOffline, tr("未连接"), "", func() ui.Element {
				return ui.PrimaryButton(tr("连接外部控制器")).OnClick(configure)
			})
		}
	}
	// Rebuild translated controls without reconnecting, losing form values
	// or reissuing requests to the router.
	ui.DynamicOn(language.choice.Get, func(string) {
		if a := current.Peek(); a != nil {
			a.language = language.code()
			a.monitor.SetLanguage(a.language)
		}
		view.Mount()
		if router != nil {
			router.dialogs(pal)
		}
	})
	if router != nil {
		router.run("status")
	} else if web && store.load != nil {
		// A slow browser read must never overwrite edits or a manual connection.
		restorePending = true
		store.load(func(addr, key string, reconnect bool) {
			if !restorePending || addr == "" {
				return
			}
			restorePending = false
			address.Set(addr)
			if reconnect {
				savedAddress = addr
				secret.Set(key)
				restored = true
				connect()
			}
		})
	}
}
