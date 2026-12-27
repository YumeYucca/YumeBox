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
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	"github.com/egoist/mygo/ui"
)

func TestNativeDashboardRoutes(t *testing.T) {
	// Exercise native controls without opening the supervisor or the user's
	// database, or changing any system proxy settings.
	cfg := model.Defaults()
	cfg.Language = "Zh"
	a := newDashboardWorkspace(t.Context(), cfg, newSession("", ""), NewSignal("首页"), NewSignal(new(traffic.Metrics)))
	a.library = NewSignal(new(profile.Library))
	a.form = NewSignal[*draft](nil)
	a.subscriptionURL = NewSignal("")
	a.profileDialogOpen = NewSignal(false)
	v := ui.NewTester(a.mountDashboard, 1180, 760)
	defer v.Close()
	find := func(label string) ui.Rect {
		t.Helper()
		r, ok := v.Find(label)
		if !ok || r.W <= 0 || r.H <= 0 {
			t.Fatalf("missing %q in %v", label, v.Texts())
		}
		return r
	}
	home := find("首页")
	find("服务检测")
	find("导入")
	for _, step := range []struct{ page, control string }{
		{"配置", "粘贴订阅链接"},
		{"连接", "搜索主机、进程或代理链"},
		{"日志", "搜索日志"},
		{"首页", "服务检测"},
	} {
		a.navigate(step.page)
		v.Advance(time.Second)
		find(step.control)
		if r := find(step.page); r.X != home.X || r.W != home.W {
			t.Fatalf("page switcher moved from %+v to %+v", home, r)
		}
	}
}

func TestUnavailableKernelCanBeReplacedWithoutMaskingSelection(t *testing.T) {
	cfg := model.Defaults()
	cfg.Language = "Zh"
	cfg.Kernel = model.KernelCustom
	a := newDashboardWorkspace(t.Context(), cfg, newSession("", ""), NewSignal("首页"), NewSignal(new(traffic.Metrics)))
	a.kernelList = NewSignalFunc([]model.KernelInfo{
		{ID: model.KernelAlpha, Name: model.KernelName(model.KernelAlpha), Available: true, Bundled: true},
		{ID: model.KernelCustom, Name: model.KernelName(model.KernelCustom), Incompatible: true},
	}, slices.Equal)
	a.kernelProgress = NewSignal(kernelDownloadState{})
	v := ui.NewTester(func() { a.settingsKernelChooser(paletteFor()) }, 620, 540)
	defer v.Close()
	for _, text := range []string{"自定义 Mihomo · 不可用", "替换", "卸载"} {
		if _, ok := v.Find(text); !ok {
			t.Fatalf("missing %q in %v", text, v.Texts())
		}
	}
	if err := v.Click("自定义 Mihomo · 不可用"); err != nil {
		t.Fatal(err)
	}
	v.Advance(time.Second)
	if !v.HasExactText("Mihomo Alpha (内置)") {
		t.Fatalf("cannot switch back to bundled Mihomo: %v", v.Texts())
	}
}

func TestProfileOverrideDialogTogglesAndReorders(t *testing.T) {
	cfg := model.Defaults()
	cfg.Language = "Zh"
	a := newDashboardWorkspace(t.Context(), cfg, newSession("", ""), NewSignal("配置"), NewSignal(new(traffic.Metrics)))
	a.overrideDialogOpen = NewSignal(false)
	a.overrideDraft = NewSignal[*overrideBindingDraft](nil)
	a.openOverrideBindings(model.Profile{ID: "profile", Name: "Test profile"})
	v := ui.NewTester(func() { a.overrideBindingDialog(paletteFor()) }, 620, 600)
	defer v.Close()
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatalf("click %q: %v (%v)", label, err, v.Texts())
		}
		v.Advance(time.Second)
	}
	if v.HasExactText("添加") || v.HasExactText("下移") {
		t.Fatal("unexpected separate attachment controls")
	}
	draft := a.overrideDraft.Peek()
	click("防止 DNS 泄露")
	click("添加直连规则")
	first, ok := v.Find("防止 DNS 泄露")
	second, found := v.Find("添加直连规则")
	if !ok || !found || first.H <= 0 || second.Y <= first.Y {
		t.Fatalf("unexpected row layout: %v %v", first, second)
	}
	v.Drag(ui.Point{X: first.X - 20, Y: first.Center().Y + 10}, ui.Point{X: second.X - 20, Y: second.Center().Y + 22})
	v.Advance(time.Second)
	want := []model.OverrideBinding{{ID: "builtin-add-direct-rules", Enabled: true}, {ID: "builtin-prevent-dns-leak", Enabled: true}}
	if !slices.Equal(draft.bindings(), want) {
		t.Fatalf("toggle or reorder failed: %+v", draft.bindings())
	}
	sw, ok := v.AccessByRole(ui.RoleSwitch, "添加直连规则")
	if !ok || !sw.Checked {
		t.Fatalf("missing enabled switch: %+v", sw)
	}
	v.ClickAt(sw.Bounds.Center())
	v.Advance(time.Second)
	if !slices.Equal(draft.bindings(), want[1:]) {
		t.Fatal("switch did not disable the override")
	}
	click("取消")
	if a.overrideDialogOpen.Peek() || len(a.cfg.Peek().OverrideLibrary.Bindings("profile")) != 0 {
		t.Fatal("cancel published the draft")
	}
}

func TestOverrideDialogScrollAndExistingOrder(t *testing.T) {
	cfg := model.Defaults()
	cfg.Language = "Ru"
	cfg.DefaultOverride = "mode: rule"
	chain := []model.OverrideBinding{{ID: "builtin-pudding-dog"}, {ID: "builtin-prevent-dns-leak", Enabled: true}}
	cfg.OverrideLibrary = cfg.OverrideLibrary.WithBindings("profile", chain)
	for i := range 12 {
		cfg.OverrideLibrary = cfg.OverrideLibrary.WithFiles(model.OverrideFile{
			ID: strconv.Itoa(i), Name: strings.Repeat("Example ", 15) + strconv.Itoa(i), Ext: "yaml",
		})
	}
	a := newDashboardWorkspace(t.Context(), cfg, newSession("", ""), NewSignal("配置"), NewSignal(new(traffic.Metrics)))
	a.overrideDialogOpen = NewSignal(false)
	a.overrideDraft = NewSignal[*overrideBindingDraft](nil)
	a.openOverrideBindings(model.Profile{ID: "profile", Name: strings.Repeat("Long name ", 20)})
	v := ui.NewTester(func() { a.overrideBindingDialog(paletteFor()) }, 650, 550)
	defer v.Close()
	first, ok := v.Find(a.tr("布丁狗的订阅转换"))
	if !ok || !slices.Equal(a.overrideDraft.Peek().bindings(), chain) {
		t.Fatal("lost an existing binding or its position")
	}
	v.Scroll(first.Center(), 0, 1500)
	v.Advance(time.Second)
	last := cfg.OverrideLibrary.Files[11]
	row, ok := v.AccessByRole(ui.RoleSwitch, last.Name)
	save, visible := v.Find(a.tr("保存"))
	if !ok || row.Offscreen || !visible || row.Bounds.Y+row.Bounds.H > save.Y || save.Y+save.H > 550 {
		t.Fatalf("scrolling must keep the last switch and save action visible: %+v, %+v", row, save)
	}
}

func TestDesktopOverrideCardsUseProfileGridAndMenu(t *testing.T) {
	cfg := model.Defaults()
	cfg.Language = "Zh"
	cfg.DefaultOverride = "mode: rule\n"
	name := "一份名称很长、需要在卡片内截断显示的本地导入覆写文件.yaml"
	cfg.OverrideLibrary = cfg.OverrideLibrary.WithFiles(model.OverrideFile{
		ID: "local", Name: name, Ext: "yaml", Content: "mode: direct\n",
	})
	a := newDashboardWorkspace(t.Context(), cfg, newSession("", ""), NewSignal("配置"), NewSignal(new(traffic.Metrics)))
	a.library = NewSignal(&profile.Library{Profiles: []model.Profile{
		{ID: "first", Name: "测试订阅一", Source: "https://example.invalid/first"},
		{ID: "second", Name: "测试订阅二", Source: "https://example.invalid/second"},
	}})
	a.form = NewSignal[*draft](nil)
	a.subscriptionURL = NewSignal("")
	a.profileDialogOpen = NewSignal(false)
	v := ui.NewTester(a.mountDashboard, 1180, 760)
	defer v.Close()
	find := func(label string) ui.Rect {
		t.Helper()
		r, ok := v.Find(label)
		if !ok || r.W <= 0 || r.H <= 0 {
			t.Fatalf("missing %q in %v", label, v.Texts())
		}
		return r
	}
	profileLeft, profileRight := find("测试订阅一"), find("测试订阅二")
	a.navigate("覆写")
	v.Advance(time.Second)
	url := find("粘贴覆写链接")
	v.ClickAt(url.Center())
	v.Type("https://example.invalid/rules.yaml")
	v.Advance(time.Second)
	if a.overrideURL.Peek() != "https://example.invalid/rules.yaml" || a.subscriptionURL.Peek() != "" {
		t.Fatal("override input must be independent of subscription input")
	}
	find("导入")
	left, right := find("防止 DNS 泄露"), find("添加直连规则")
	if left != profileLeft || right != profileRight {
		t.Fatalf("override cards %v %v do not match profile grid %v %v", left, right, profileLeft, profileRight)
	}
	v.ClickAt(ui.Point{X: left.X + left.W - 28, Y: left.Y + 28})
	v.Advance(time.Second)
	find("查看覆写")
	if len(a.overrideWindows.Peek()) != 0 {
		t.Fatal("opening the card menu also opened the editor")
	}
	v.Key(0, ui.KeyEscape)
	v.Advance(time.Second)
	v.Resize(720, 760)
	v.Advance(time.Second)
	left, right = find("防止 DNS 泄露"), find("添加直连规则")
	if left.X != right.X || left.W != right.W || right.Y < left.Y+left.H {
		t.Fatalf("narrow override cards did not stack: %v %v", left, right)
	}
	find("默认覆写")
	local := find(name)
	v.ClickAt(ui.Point{X: local.X + local.W - 28, Y: local.Y + 28})
	v.Advance(time.Second)
	find("编辑文件")
	find("删除覆写")
}

func TestOverrideEditorReadOnlyAndDraft(t *testing.T) {
	cfg := model.Defaults()
	cfg.Language = "Zh"
	a := newDashboardWorkspace(t.Context(), cfg, newSession("", ""), NewSignal("覆写"), NewSignal(new(traffic.Metrics)))
	for _, file := range []model.OverrideFile{
		{ID: "builtin-test", Name: "Builtin", Ext: "js", Content: "function main(p){return p}"},
		{Name: "默认覆写", Ext: "yaml"},
		{ID: "local", Name: "Local", Ext: "yaml", Content: "mode: rule"},
	} {
		t.Run(file.Name, func(t *testing.T) {
			d := newOverrideDocument(file)
			v := ui.NewTester(func() { a.overrideEditorView(paletteFor(), d, func() {}) }, 960, 700)
			defer v.Close()
			if d.doc.ReadOnly != (file.ID == "builtin-test") || v.HasExactText("保存") == d.doc.ReadOnly || v.HasExactText("清除覆写") != (file.ID == "") {
				t.Fatalf("unexpected editor actions for %q: %v", file.Name, v.Texts())
			}
			if !d.doc.ReadOnly {
				v.Type("# modified")
				v.Advance(time.Second)
				if !d.doc.Buffer.Modified() {
					t.Fatal("editor lost draft")
				}
				d.confirmDiscard.Set(true)
				v.Advance(time.Second)
				if err := v.Click("继续编辑"); err != nil || !d.doc.Buffer.Modified() {
					t.Fatalf("resume draft: %v", err)
				}
				if file.ID == "" {
					if err := v.Click("清除覆写"); err != nil || d.doc.Buffer.Modified() || d.doc.Buffer.Len() != 0 {
						t.Fatalf("clear draft: %v", err)
					}
					v.Advance(time.Second)
					if !v.HasExactText("已保存") {
						t.Fatal("clear did not update save status")
					}
				}
			}
		})
	}
}
