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

package pages

import (
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Only metadata crosses the bridge while browsing. YAML and subscription
// URLs are requested separately when opening the corresponding editor.
type ProfileLibrary struct {
	model.Library
	remote map[string]bool
}

func DecodeLibrary(raw string) (*ProfileLibrary, error) {
	var data struct {
		Active   string
		Profiles []struct {
			model.Profile
			Remote, CustomName bool
			Title              string
		}
	}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, err
	}
	lib := &ProfileLibrary{Library: model.Library{Active: data.Active}, remote: map[string]bool{}}
	for _, row := range data.Profiles {
		p := row.Profile
		if row.Remote {
			lib.remote[p.ID] = true
			if title := profile.DecodeSubscriptionTitle(row.Title); !row.CustomName && title != "" {
				p.Name = title
			}
		}
		lib.Profiles = append(lib.Profiles, p)
	}
	return lib, nil
}

func (r *routerView) library() *ProfileLibrary {
	if lib := r.state.Get().Library; lib != nil {
		return lib
	}
	return &ProfileLibrary{}
}

func (r *routerView) profileToolbar(pal *dashboard.Palette, tr func(string) string, layout ui.Reader[dashboard.Layout]) {
	submit := func() {
		if r.locked() {
			return
		}
		link := strings.TrimSpace(r.subscription.Peek())
		if link == "" {
			r.run("upload")
			return
		}
		u, err := url.Parse(link)
		if err == nil && (u.Scheme == "clash" || u.Scheme == "clashmeta") {
			link = u.Query().Get("url")
			u, err = url.Parse(link)
		}
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			r.failure.Set("请输入有效的 HTTPS 订阅链接。")
			return
		}
		r.execute("subscribe", Settings{Name: u.Hostname(), Subscription: link})
	}
	minimum := dashboard.ActionWidth(tr("导入"))
	profileLayout := ui.NewMemo(func() dashboard.Layout {
		d := layout.Get()
		d.Tab = max(d.Tab, minimum)
		return d
	})
	width := func() float32 { return profileLayout.Get().Tab }
	dashboard.ProfileToolbar(pal, tr, r.subscription, profileLayout, submit, func() {
		dashboard.ImportButton(pal, tr, r.subscription, width, func(bool) func() bool { return r.locked }, submit)
	})
}

// Keep only the latest choice while a selection or an automatic settings
// save owns the router. Never overlap two reloads or retry a failed write.
func (r *routerView) selectProfile(id string) {
	st := r.state.Peek()
	if !st.Writable || st.Library == nil || r.host.Call == nil {
		return
	}
	if _, ok := st.Library.Find(id); !ok {
		return
	}
	switch r.pending.Peek() {
	case "select", "save":
		r.selection.Set(id)
	case "":
		if id != st.Library.Active {
			r.selection.Set(id)
			r.execute("select", Settings{ID: id})
		}
	}
}

func (r *routerView) finishSelection(sent string, failed bool) {
	next := r.selection.Peek()
	r.selection.Set("")
	if !failed && next != "" && next != sent {
		r.selectProfile(next)
	}
}

func (r *routerView) profiles(pal *dashboard.Palette, tr func(string) string) dashboard.Profiles {
	actions := func(action string) func(model.Profile) {
		return func(p model.Profile) { r.execute(action, Settings{ID: p.ID, Name: p.Name}) }
	}
	clock := ui.NewSignal(time.Now())
	var tick func()
	var stop func()
	tick = func() { clock.Set(time.Now()); stop = r.view.After(time.Minute, tick) }
	tick()
	ui.OnCleanup(func() { stop() })
	return dashboard.Profiles{
		Library: func() *model.Library { return &r.library().Library },
		Remote:  func(p model.Profile) bool { return r.library().remote[p.ID] },
		Clock:   clock.Get, Tr: tr,
		Empty: func() {
			r.empty.Fill(pal, pal.Card, "profiles", dashboard.EmptySceneInbox, tr("导入第一份配置"), tr("粘贴订阅链接，或点击导入选择 YAML 文件。"), nil)
		},
		Select: r.selectProfile, SelectInMenu: true,
		EditOverrides: func(p model.Profile) { r.openEdit("bindings", Settings{ID: p.ID, Name: p.Name}, Settings{}) },
		EditFile:      actions("read"), Edit: actions("details"), Update: actions("update"), EditLocked: r.locked,
		Locked: func(model.Profile) bool { return r.locked() },
		Delete: func(p model.Profile) {
			if st := r.state.Peek(); st.Running && p.ID == r.library().Active {
				r.failure.Set("请先停止服务或切换到其他配置。")
				return
			}
			r.openEdit("delete", Settings{ID: p.ID, Name: p.Name}, Settings{})
		},
	}
}

type profileEdit struct {
	action, id   string
	name, source *ui.Signal[string]
	doc          *editor.State
	discard      *ui.Signal[bool]
}

func (r *routerView) openEdit(action string, p, loaded Settings) {
	d := &profileEdit{action: action, id: p.ID, name: ui.NewSignal(p.Name), source: ui.NewSignal(loaded.Subscription)}
	if action == "read" {
		d.doc = dashboard.Document(loaded.Content, "config.yaml")
	}
	r.failure.Set("")
	r.editor.Set(d)
}

func (r *routerView) dialogs(pal *dashboard.Palette) {
	open := ui.NewSignal(false)
	ui.Watch(r.editor.Get, func(d, _ *profileEdit) { open.Set(d != nil) })
	ui.Watch(open.Get, func(visible, was bool) {
		if !visible && was {
			if r.pending.Peek() != "" {
				open.Set(true)
				return
			}
			if d := r.editor.Peek(); d != nil && d.discard != nil && d.doc.Buffer.Modified() {
				d.discard.Set(true)
				open.Set(true)
				return
			}
			r.editor.Set(nil)
			r.failure.Set("")
		}
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Padding(18), s.Background(pal.Overlay))
		panel.Style(s.Width(480), s.MaxWidth(s.Fill), s.MaxHeight(s.Fill), s.Padding(20), s.Radius(18), s.Background(pal.Popover), s.Gap(14)).Children(func() {
			ui.DynamicOn(r.editor.Get, func(d *profileEdit) {
				if d == nil {
					return
				}
				if d.action == "bindings" || d.action == "override" || d.action == "override_delete" {
					r.overrideDialog(pal, panel, d, func() { open.Set(false) })
					return
				}
				title, save, action := r.tr("编辑配置"), r.tr("保存"), "edit"
				if d.action == "read" {
					title = d.name.Peek()
					action = "save_file"
					panel.Style(s.Width(960), s.Height(680))
				}
				if d.action == "delete" {
					title = r.tr("确认删除配置？")
					save = r.tr("确认删除")
					action = "delete"
				}
				ui.Text(title).Style(heading)
				switch d.action {
				case "delete":
					ui.Text(d.name).Style(muted)
				case "read":
					dashboard.CodeView(pal, d.doc)
				default:
					ui.Text(r.tr("配置名称")).Style(muted)
					ui.TextInput(d.name).Label(r.tr("配置名称")).Style(s.Width(s.Fill), s.Height(36))
					if r.library().remote[d.id] {
						ui.Text(r.tr("订阅链接")).Style(muted)
						ui.TextInput(d.source).Password(true).Label(r.tr("订阅链接")).Style(s.Width(s.Fill), s.Height(36))
					}
				}
				ui.Show(func() bool { return r.failure.Get() != "" }, func() { ui.Text(func() string { return r.tr(r.failure.Get()) }).Style(s.TextColor(pal.Danger)) })
				ui.Row().Style(row).Children(func() {
					ui.Spacer()
					ui.Button(r.tr("取消")).Disabled(r.busy).OnClick(func() { open.Set(false) })
					ui.PrimaryButton(save).Disabled(r.locked).OnClick(func() {
						draft := Settings{ID: d.id, Name: strings.TrimSpace(d.name.Peek()), Subscription: strings.TrimSpace(d.source.Peek())}
						if d.doc != nil {
							draft.Content = d.doc.Buffer.String()
						}
						r.execute(action, draft)
					})
				})
			})
		})
	})
}
