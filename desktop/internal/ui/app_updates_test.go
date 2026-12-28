//go:build !js

package ui

import (
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/appupdate"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestDesktopUpdateControls(t *testing.T) {
	cfg := model.Defaults()
	cfg.Language = "Zh"
	a := &workspace{cfg: NewSignal(cfg), background: t.Context()}
	a.startUpdates(appupdate.Build{})
	if a.updateSettings != nil || a.updateAvailable != nil {
		t.Fatal("local builds must stay offline")
	}
	u := &appUpdates{workspace: a, build: appupdate.Build{UpdateChannel: appupdate.Nightly}, state: NewSignal(updateState{})}
	v := ui.NewTester(func() { u.settingsPage(paletteFor()) }, 520, 420)
	defer v.Close()
	check := func(labels ...string) {
		t.Helper()
		v.Advance(time.Second)
		for _, label := range labels {
			if _, ok := v.Find(label); !ok {
				t.Fatalf("missing %q in %v", label, v.Texts())
			}
		}
	}
	check("自动检查更新", "检查更新", "稳定版", "Nightly")
	r := &appupdate.Release{VersionName: "1.1.0-n.1234abcd", VersionCode: 6000, Notes: "- Desktop fix"}
	u.state.Set(updateState{release: r, status: "发现新版本"})
	check("前往下载", "更新日志 · 1.1.0-n.1234abcd (6000)", r.Notes)
	signed := *r
	signed.Update = &mygo.Update{}
	u.state.Set(updateState{release: &signed, status: "发现新版本"})
	check("安装更新")
	u.state.Set(updateState{release: &signed, installing: true, percent: 35, status: "下载中"})
	check("下载中 · 35%", "取消")
	u.state.Set(updateState{release: &signed, installed: true, status: "重启后生效"})
	check("重启应用")
}
