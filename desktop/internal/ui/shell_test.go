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

func TestProfileOverrideDialogAttachesDisablesAndSorts(t *testing.T) {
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
	click("添加")
	click("添加")
	draft := a.overrideDraft.Peek()
	want := []model.OverrideBinding{{ID: "builtin-prevent-dns-leak"}, {ID: "builtin-add-direct-rules"}}
	if !slices.Equal(draft.chain.Peek(), want) {
		t.Fatalf("new attachments must be disabled: %+v", draft.chain.Peek())
	}
	click("防止 DNS 泄露")
	click("下移")
	want[0], want[1] = want[1], want[0]
	want[1].Enabled = true
	if !slices.Equal(draft.chain.Peek(), want) {
		t.Fatalf("toggle or reorder failed: %+v", draft.chain.Peek())
	}
	click("取消")
	if a.overrideDialogOpen.Peek() || len(a.cfg.Peek().OverrideLibrary.Bindings("profile")) != 0 {
		t.Fatal("cancel published the draft")
	}
}
