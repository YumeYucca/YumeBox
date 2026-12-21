// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type profileInfoDraft struct {
	original        profile.Profile
	adding          bool
	name, source    *Signal[string]
	agent, interval *Signal[string]
}

type profileFileDraft struct {
	item profile.Profile
	doc  *editor.State
}

func (a *workspace) profiles(pal *palette) {
	if d := a.form.Get(); d != nil && !d.adding {
		a.editView(pal, d)
		return
	}
	if a.profileFile != nil {
		a.profileFileView(pal)
		return
	}
	lib := a.library.Peek()
	if lib == nil || len(lib.Profiles) == 0 {
		ui.Column(appCtx).Grow(1).MinHeight(0).FillWidth().Gap(8).Children(func() {
			contentColumn(980).Padding(6, 0, 0, 0).Children(func() { a.profileToolbar(pal) })
			a.emptyStateFill(pal, pal.card, "profiles-empty", a.tr("导入第一份配置"), a.tr("拖入 YAML 文件，或添加订阅链接。"))
		})
		return
	}
	scrollArea("profiles", nil, func() {
		contentColumn(980).Gap(8).Padding(6, 0).Children(func() {
			a.profileToolbar(pal)
			ui.Column(appCtx).Gap(workspaceCardGap).Children(func() {
				for i, p := range lib.Profiles {
					a.profileCard(pal, *lib, i, p)
				}
			})
		})
	}).Grow(1).MinHeight(0)
}

func (a *workspace) profileToolbar(pal *palette) {
	ui.Row(appCtx).Gap(8).AlignItems(ui.Center).Children(func() {
		textField("profile-url", a.profileURL, a.tr("订阅链接"), 0, pal).Grow(1).MinWidth(0)
		paste := action.ActionIcon(appCtx, symbols["copy"], action.ActionIconProps{
			Size: theme.Middle, BlockSize: 32, GlyphSize: 16, Title: a.tr("粘贴订阅链接"),
		})
		if paste.Clicked() {
			a.profileURL.Set(strings.TrimSpace(mygo.Clipboard.ReadText()))
		}
		importBtn := primaryBtn("profile-import", a.tr("导入"), pal).
			Disabled(a.busy.Get() || strings.TrimSpace(a.profileURL.Get()) == "")
		if importBtn.Clicked() {
			a.importProfileURL(strings.TrimSpace(a.profileURL.Get()))
		}
		items := []overlay.MenuItem{
			{Key: "open", Label: a.tr("打开本地配置")},
			{Key: "new", Label: a.tr("新建本地配置")},
			{Key: "import", Label: a.tr("导入远程配置")},
		}
		chosen := overlay.DropdownMenu(appCtx, &a.profileAddOpen, overlay.DropdownMenuProps{Items: items}, func(t ui.Element) {
			action.StyleButton(appCtx, t, "", action.ButtonProps{Variant: action.Primary, Size: theme.Middle})
			t.Children(func() { ui.Icon(appCtx, symbols["plus"]).FontSize(16) })
		})
		switch chosen {
		case "open":
			a.pick(a.tr("导入配置"), a.importPath)
		case "new":
			p := profile.New("新配置")
			p.Content = []byte("proxies: []\nproxy-groups: []\nrules: []\n")
			lib := *a.library.Peek()
			a.run("保存配置", func(ctx context.Context) (completion, error) {
				return func() { a.changeLibrary(lib.With(p), &p, "") }, nil
			})
		case "import":
			a.editProfileInfo(profile.New(""), true)
		}
	})
}

func (a *workspace) importProfileURL(raw string) {
	p := profile.New("")
	p.Source = raw
	if !p.Remote() {
		a.problem.Set("订阅链接无效")
		return
	}
	cfg := a.cfg.Peek()
	lib := *a.library.Peek()
	a.run("导入订阅", func(ctx context.Context) (completion, error) {
		fresh, err := profile.Fetch(ctx, p, cfg.UserAgent)
		if err != nil {
			return nil, err
		}
		return func() {
			a.profileURL.Set("")
			a.changeLibrary(lib.With(fresh), &fresh, "")
		}, nil
	})
}

func (a *workspace) addProfileDrawer() {
	open := a.profileDrawer
	visible := open.Get()
	if !visible && a.profileDrawerWasOpen {
		if a.busy.Peek() {
			open.Set(true)
			visible = true
		} else if d := a.form.Peek(); d != nil && d.adding {
			if d.dirty() {
				d.confirmDiscard.Set(true)
				open.Set(true)
				visible = true
			} else {
				a.clearDraft()
			}
		}
	}
	a.profileDrawerWasOpen = visible
	title := a.tr("添加配置")
	feedback.Drawer(appCtx, open.Ptr(), feedback.DrawerProps{
		Placement: feedback.Right, Title: title, Size: 520,
	}, func() {
		pal := paletteFor()
		a.feedback(pal)
		_, windowH := appCtx.Size()
		ui.Column(appCtx).Height(max(windowH-80, 200)).MinHeight(0).Children(func() {
			if d := a.form.Get(); d != nil && d.adding {
				a.editView(pal, d)
				return
			}
			scrollArea("profile-sources", nil, func() { a.profileSources(pal) }).Grow(1).MinHeight(0)
		})
	})
}

func (a *workspace) profileSources(pal *palette) {
	type source struct {
		key, label string
		icon       *ui.SVG
		open       func()
	}
	sources := []source{
		{"link", "订阅链接", lucide.Link(), func() { a.edit(profile.New("")) }},
		{"file", "本地文件", lucide.Folder(), func() { a.pick("导入配置", a.importPath) }},
		{"qr", "二维码", lucide.QrCode(), func() { a.pick("选择二维码图片", a.importQR) }},
		{"clipboard", "剪贴板", lucide.Copy(), a.importProfileClipboard},
	}
	items := make([]display.ListItem, 0, len(sources))
	actions := make(map[string]func(), len(sources))
	for _, s := range sources {
		items = append(items, display.ListItem{Key: s.key, Label: a.tr(s.label), Icon: s.icon, Disabled: a.busy.Get()})
		actions[s.key] = s.open
	}
	clicked := display.List(appCtx, display.ListProps{Items: items, Variant: display.ListFilled})
	if fn := actions[clicked]; fn != nil {
		fn()
	}
}

func (a *workspace) importProfileClipboard() {
	raw := strings.TrimSpace(mygo.Clipboard.ReadText())
	p := profile.New("")
	p.Source = raw
	if !p.Remote() {
		p.Source = ""
		p.Name = "剪贴板"
		p.Content = []byte(raw)
	}
	a.edit(p)
}

func (a *workspace) profileFromNow(ms int64) string {
	if ms <= 0 {
		return ""
	}
	d := time.Since(time.UnixMilli(ms))
	switch {
	case d < time.Minute:
		return a.tr("刚刚")
	case d < time.Hour:
		return fmt.Sprintf(a.tr("%d 分钟前"), int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf(a.tr("%d 小时前"), int(d.Hours()))
	default:
		return fmt.Sprintf(a.tr("%d 天前"), int(d.Hours()/24))
	}
}

func (a *workspace) profileCard(pal *palette, lib profile.Library, index int, p profile.Profile) {
	active := p.ID == lib.Active
	kind, icon := a.tr("本地"), "scroll-text"
	if p.Remote() {
		kind, icon = a.tr("订阅"), "link"
	}
	parts := []string{kind}
	if p.Total > 0 {
		parts = append(parts, formatBytes(p.Upload+p.Download)+" / "+formatBytes(p.Total))
	}
	if p.Encrypted() {
		parts = append(parts, "AGE")
	}
	detail := strings.Join(parts, " · ")
	card := layout.Block(appCtx.Key("profile-"+p.ID), layout.BlockProps{Variant: layout.BlockBorderless, Clickable: true}).
		Row().FillWidth().MinHeight(76).Padding(12, 16).Gap(14).AlignItems(ui.Center).
		Radius(workspaceCardRadius).Border(1, pal.cardBorder).Cursor(ui.CursorPointer).Label(p.Name)
	interacted := false
	card.Children(func() {
		ui.Box(appCtx).Width(48).Height(48).Shrink(0).Radius(24).
			Border(1, pal.cardBorder).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			symbol(icon, 20).TextColor(pal.text)
		})
		ui.Column(appCtx).Grow(1).MinWidth(0).Gap(3).Children(func() {
			display.Text(appCtx, p.Name, display.TextProps{Strong: true, FontSize: fontPx(15.5), Rows: 1}).Tooltip(p.Name)
			display.Text(appCtx, detail, display.TextProps{Type: display.TextSecondary, FontSize: fontPx(13), Rows: 1}).Tooltip(detail)
		})
		on := active
		sw := switchControl("profile-enable-"+p.ID, &on, a.tr("启用"), theme.Small).Disabled(a.busy.Get())
		if sw.Changed() {
			interacted = true
			if on && !active {
				next := lib
				next.Active = p.ID
				a.changeLibrary(next, nil, "")
			} else if !on && active {
				a.invalidate()
			}
		}
	})
	if card.Clicked() && !interacted {
		a.openProfileDetail(p)
	}
}

func (a *workspace) openProfileDetail(p profile.Profile) {
	a.profileDetailID = p.ID
	if a.profileDetailOpen == nil {
		a.profileDetailOpen = NewSignal(true)
		return
	}
	if a.profileDetailOpen.Get() {
		a.invalidate()
		return
	}
	a.profileDetailOpen.Set(true)
}

func (a *workspace) profileDetailDrawer() {
	open := a.profileDetailOpen
	if open == nil || !open.Get() {
		return
	}
	lib := a.library.Peek()
	p, ok := lib.Find(a.profileDetailID)
	if !ok {
		return
	}
	feedback.Drawer(appCtx, open.Ptr(), feedback.DrawerProps{
		Placement: feedback.Right, Title: p.Name, Size: 440,
	}, func() {
		pal := paletteFor()
		a.feedback(pal)
		_, windowH := appCtx.Size()
		ui.Column(appCtx).Height(max(windowH-80, 200)).MinHeight(0).Children(func() {
			scrollArea("profile-detail", nil, func() {
				ui.Column(appCtx).Gap(14).Children(func() {
					kind := a.tr("本地")
					if p.Remote() {
						kind = a.tr("订阅")
					}
					if p.Encrypted() {
						kind += " · AGE"
					}
					profileDetailRow(pal, a.tr("类型"), kind)
					if p.Source != "" {
						profileDetailRow(pal, a.tr("订阅地址"), p.Source)
					}
					if p.UpdatedAt > 0 {
						profileDetailRow(pal, a.tr("更新时间"), time.UnixMilli(p.UpdatedAt).Format("2006-01-02 15:04"))
					}
					if p.Remote() && p.Interval > 0 {
						profileDetailRow(pal, a.tr("更新间隔（小时）"), strconv.FormatInt(p.Interval/3600000, 10))
					}
					if p.Expire > 0 {
						profileDetailRow(pal, a.tr("到期"), time.UnixMilli(p.Expire).Format("2006-01-02"))
					}
					used := p.Upload + p.Download
					if p.Total > 0 {
						profileDetailRow(pal, a.tr("流量"), formatBytes(used)+" / "+formatBytes(p.Total))
					} else if used > 0 {
						profileDetailRow(pal, a.tr("流量"), formatBytes(used))
					}
					if p.UserAgent != "" {
						profileDetailRow(pal, "User-Agent", p.UserAgent)
					}
					workspaceRule(pal)
					ui.Row(appCtx).Gap(8).Wrap().Children(func() {
						if p.Remote() {
							update := primaryBtn("profile-detail-update", a.tr("更新"), pal).Disabled(a.busy.Get())
							if update.Clicked() {
								a.updateProfile(p)
							}
						}
						info := actionBtn("profile-detail-info", a.tr("编辑信息"), pal).Disabled(a.busy.Get())
						if info.Clicked() {
							open.Set(false)
							a.editProfileInfo(p, false)
						}
						edit := actionBtn("profile-detail-file", a.tr("编辑文件"), pal).Disabled(a.busy.Get())
						if edit.Clicked() {
							open.Set(false)
							a.openProfileFile(p)
						}
						del := actionBtn("profile-detail-delete", a.tr("删除"), pal).Disabled(a.busy.Get())
						if del.Clicked() {
							open.Set(false)
							a.confirm = &confirmation{
								open: true, title: a.tr("确认删除配置？"), detail: p.Name, action: a.tr("确认删除"),
								run: func() { a.changeLibrary(lib.Remove(p.ID), nil, "") },
							}
							a.invalidate()
						}
					})
				})
			}).Grow(1).MinHeight(0)
		})
	})
}

func profileDetailRow(pal *palette, label, value string) {
	ui.Row(appCtx).Gap(12).AlignItems(ui.Start).Children(func() {
		display.Text(appCtx, label, display.TextProps{Type: display.TextSecondary, FontSize: fontPx(13)}).Width(96).Shrink(0)
		display.Text(appCtx, value, display.TextProps{FontSize: fontPx(13), Rows: 1}).Grow(1).MinWidth(0).Tooltip(value)
	})
}

func (a *workspace) editProfileInfo(p profile.Profile, adding bool) {
	a.profileInfo = &profileInfoDraft{
		original: p, adding: adding,
		name: NewSignal(p.Name), source: NewSignal(p.Source),
		agent:    NewSignal(p.UserAgent),
		interval: NewSignal(strconv.FormatInt(p.Interval/3600000, 10)),
	}
	a.profileInfoOpen.Set(true)
}

func (a *workspace) saveProfileInfo(info *profileInfoDraft) {
	p := info.original
	p.Name = strings.TrimSpace(info.name.Get())
	p.Source = strings.TrimSpace(info.source.Get())
	p.UserAgent = strings.TrimSpace(info.agent.Get())
	hours, err := strconv.Atoi(info.interval.Get())
	if err != nil || hours < 0 || hours > 8760 {
		a.problem.Set("更新间隔请输入 0–8760 小时")
		return
	}
	p.Interval = int64(hours) * 3600000
	if p.Source != "" && !p.Remote() {
		a.problem.Set("订阅链接无效")
		return
	}
	if p.Name == "" && !p.Remote() {
		a.problem.Set("请填写配置名称")
		return
	}
	lib := *a.library.Peek()
	key := a.keys[p.ID]
	cfg := a.cfg.Peek()
	closeModal := func() { a.profileInfoOpen.Set(false); a.profileInfo = nil }
	needFetch := p.Remote() && (info.adding || p.Source != info.original.Source || len(p.Content) == 0)
	if !needFetch {
		if p.Name == "" {
			p.Name = profile.ResolveSubscriptionName("", p.Source, "", "")
			if p.Name == "" {
				p.Name = p.Source
			}
		}
		a.changeLibrary(lib.With(p), &p, key)
		closeModal()
		return
	}
	a.run("获取订阅", func(ctx context.Context) (completion, error) {
		fresh, err := profile.Fetch(ctx, p, cfg.UserAgent)
		if err != nil {
			return nil, err
		}
		return func() {
			a.changeLibrary(lib.With(fresh), &fresh, key)
			closeModal()
		}, nil
	})
}

func (a *workspace) profileInfoDialog() {
	open := a.profileInfoOpen
	title := a.tr("编辑信息")
	if info := a.profileInfo; info != nil && info.adding {
		title = a.tr("导入远程配置")
	}
	ok := feedback.Modal(appCtx, open.Ptr(), feedback.ModalProps{
		Title: title, Width: 560, OkText: a.tr("保存"), CancelText: a.tr("取消"), NoFooter: true,
	}, func() {
		pal := paletteFor()
		a.feedback(pal)
		info := a.profileInfo
		if info == nil {
			return
		}
		p := info.original
		ui.Column(appCtx).Gap(12).Children(func() {
			profileField(pal, a.tr("名称"), func() {
				textField("profile-info-name", info.name, a.tr("配置名称"), 0, pal).FillWidth().Grow(0)
			})
			if p.Remote() || info.source.Get() != "" {
				profileField(pal, a.tr("订阅地址"), func() {
					textField("profile-info-source", info.source, "https://", 0, pal).FillWidth().Grow(0)
				})
				profileField(pal, a.tr("指定 UA"), func() {
					textField("profile-info-agent", info.agent, a.tr("自定义 User-Agent"), 0, pal).FillWidth().Grow(0)
				})
				profileField(pal, a.tr("更新间隔（小时）"), func() {
					textField("profile-info-interval", info.interval, "24", 160, pal)
				})
			}
			ui.Row(appCtx).Justify(ui.End).Gap(8).Children(func() {
				cancel := actionBtn("profile-info-cancel", a.tr("取消"), pal)
				if cancel.Clicked() {
					a.profileInfoOpen.Set(false)
					a.profileInfo = nil
				}
				save := primaryBtn("profile-info-save", a.tr("保存"), pal).Disabled(a.busy.Get())
				if save.Clicked() {
					a.saveProfileInfo(info)
				}
			})
		})
	})
	if ok {
		a.saveProfileInfo(a.profileInfo)
	}
}

func (a *workspace) openProfileFile(p profile.Profile) {
	if p.Encrypted() {
		a.problem.Set("AGE 加密配置无法直接编辑")
		return
	}
	a.profileFile = &profileFileDraft{item: p, doc: document(string(p.Content), "config.yaml")}
	a.invalidate()
}

func (a *workspace) profileFileView(pal *palette) {
	d := a.profileFile
	ui.Row(appCtx).Gap(8).AlignItems(ui.Center).Children(func() {
		cancel := actionBtn("profile-file-cancel", a.tr("取消"), pal).Disabled(a.busy.Get())
		if cancel.Clicked() {
			a.profileFile = nil
			a.invalidate()
			return
		}
		workspaceTitle(pal, d.item.Name).Grow(1).SingleLine().Ellipsis("…").Tooltip(d.item.Name)
		save := primaryBtn("profile-file-save", a.tr("保存"), pal).Disabled(a.busy.Get())
		if save.Clicked() {
			a.saveProfileFile()
		}
	})
	if d.item.Remote() {
		display.Text(appCtx, a.tr("注意：此处编辑配置更新订阅后会还原"), display.TextProps{
			Type: display.TextSecondary, FontSize: fontPx(12.5),
		})
	}
	surfaceCard(pal).Grow(1).MinHeight(0).Padding(12).Gap(8).Clip().Children(func() {
		ui.Row(appCtx).Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(appCtx, symbols["scroll-text"]).FontSize(15).TextColor(pal.textMuted)
			display.Text(appCtx, "config.yaml", display.TextProps{Type: display.TextSecondary, FontSize: fontPx(12.5)}).Grow(1)
			display.Text(appCtx, "YAML", display.TextProps{Type: display.TextSecondary, FontSize: fontPx(12)})
		})
		appCtx.Key("profile-file-editor")
		editor.View(appCtx, d.doc).Grow(1).FillWidth().MinHeight(0)
	})
}

func (a *workspace) saveProfileFile() {
	d := a.profileFile
	if d == nil {
		return
	}
	p := d.item
	p.Content = []byte(d.doc.Buffer.String())
	p.UpdatedAt = time.Now().UnixMilli()
	lib := *a.library.Peek()
	a.profileFile = nil
	a.changeLibrary(lib.With(p), &p, a.keys[p.ID])
	a.invalidate()
}
