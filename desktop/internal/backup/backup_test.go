// SPDX-License-Identifier: AGPL-3.0-only
package backup

import (
	"archive/zip"
	"bytes"
	"errors"
	"github.com/YumeYucca/YumeBox-Desktop/internal/automation"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"github.com/YumeYucca/YumeBox-Desktop/internal/substore"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
)

func TestProfilesRoundTrip(t *testing.T) {
	a := profile.New("订阅 🐾")
	a.Content = []byte("mode: rule")
	a.Interval = 24 * hour
	a.Files = map[string][]byte{"providers/demo.yaml": []byte("proxies: []")}
	a.Source = "https://example.org/sub"
	a.Overrides = []profile.Override{{ID: "cfg-x", Name: "规则", Text: "mode: direct", Ext: "yaml"}, {ID: "cfg-y", Name: "脚本", Text: "function main(c){return c}", Ext: "js", Disabled: true}}
	b := a.Clone()
	b.Overrides[0].Text = "mode: global"
	lib := profile.Library{Active: b.ID, Profiles: []profile.Profile{a, b}}
	name := filepath.Join(t.TempDir(), "v1.zip")
	if err := Export(name, lib); err != nil {
		t.Fatal(err)
	}
	got, err := Read(name, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Profiles) != 2 || !bytes.Equal(got.Profiles[0].Files["providers/demo.yaml"], a.Files["providers/demo.yaml"]) || got.Profiles[0].ID != a.ID || got.Active != b.ID || !got.Profiles[0].Overrides[1].Disabled || got.Profiles[1].Overrides[0].Text != b.Overrides[0].Text || got.Profiles[0].Interval != a.Interval || !bytes.Equal(got.Profiles[0].Content, a.Content) {
		t.Fatal("lost profile fields")
	}
	a.Name = "local"
	merged := Merge(profile.Library{Active: a.ID, Profiles: []profile.Profile{a}}, got)
	if len(merged.Profiles) != 2 || merged.Active != a.ID || merged.Profiles[0].Name != "local" {
		t.Fatal("merge replaced local state")
	}
}
func TestInvalidBackup(t *testing.T) {
	for _, name := range []string{"../outside", "manifest.json"} {
		path := filepath.Join(t.TempDir(), "invalid.zip")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		z := zip.NewWriter(f)
		z.Create("manifest.json")
		z.Create(name)
		z.Close()
		f.Close()
		if _, err = Read(path, nil); err == nil || err.Error() != "备份中含有非法路径或重复文件" {
			t.Fatal(err)
		}
	}
}

func TestPortableSettings(t *testing.T) {
	p := profile.New("示例")
	p.Content = []byte("mode: rule")
	cfg := storage.Defaults()
	cfg.Accent = "#AC0123"
	cfg.Order = "按延迟"
	cfg.Layout = "列表"
	cfg.Theme = "深色"
	cfg.Wallpaper = "/invalid/never-trust"
	cfg.AutoStart = true
	policy := automation.Policy{Enabled: true, Rules: []automation.Rule{{SSID: "test:网", Action: automation.Start, Profile: p.ID}}}
	b := Capture(profile.Library{}.With(p), cfg, []Backend{{"a", "IPv6", "https://[::1]:9090"}, {"b", "nested", "http://example.org/path"}}, policy)
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 3))); err != nil {
		t.Fatal(err)
	}
	b.Wallpaper = buf.Bytes()
	path := filepath.Join(t.TempDir(), "bundle.zip")
	if err := ExportBundle(path, b); err != nil {
		t.Fatal(err)
	}
	got, err := ReadBundle(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	settings := got.Settings(storage.Defaults())
	if settings.Accent != cfg.Accent || settings.Theme != cfg.Theme || settings.Quote != cfg.Quote || settings.Author != cfg.Author || settings.Order != cfg.Order || settings.Layout != cfg.Layout || settings.Wallpaper != "" || settings.AutoStart || !bytes.Equal(b.Wallpaper, got.Wallpaper) {
		t.Fatal(settings)
	}
	if len(*got.Backends) != 1 || (*got.Backends)[0] != (*b.Backends)[0] || got.Wifi.Enabled || got.Wifi.Rules[0] != policy.Rules[0] {
		t.Fatal(got)
	}
	saved, err := SaveWallpaper(t.TempDir(), got.Wallpaper)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.LoadWallpaper(saved); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveWallpaper(t.TempDir(), []byte("text")); err == nil {
		t.Fatal("accepted invalid wallpaper")
	}
	copy := got.MergeWith(b)
	if len(*copy.Backends) != 2 || copy.Wifi.Enabled != policy.Enabled || len(copy.Wifi.Rules) != 1 {
		t.Fatal(copy)
	}
}

func TestDesktopRestoreRollback(t *testing.T) {
	cfg := storage.Defaults()
	cfg.Language = "Ja"
	cfg.Classic = true
	cfg.NoLens = true
	cfg.BiasX = .32
	cfg.Saturation = 1.8
	cfg.Port = 10244
	cfg.Still = true
	cfg.Source = "moe"
	bundle := Capture(profile.Library{}, cfg, nil, automation.Policy{})
	bundle.SubData = map[string][]byte{"subs/list.json": []byte("[1]")}
	root := t.TempDir()
	path := filepath.Join(root, "test.zip")
	if err := ExportBundle(path, bundle); err != nil {
		t.Fatal(err)
	}
	android, err := ReadBundle(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := android.Settings(storage.Defaults())
	if !got.Classic || !got.NoLens || got.BiasX != .32 || got.Language != "Ja" || got.Saturation != 1.8 || got.Port == cfg.Port {
		t.Fatal(got)
	}
	bundle.WithDesktop(cfg, substore.Defaults())
	if err := ExportBundle(path, bundle); err != nil {
		t.Fatal(err)
	}
	restored, err := ReadBundle(path, nil)
	if err != nil || restored.Settings(storage.Defaults()) != cfg {
		t.Fatalf("settings round trip: %v", err)
	}
	if err := restored.RestoreSubData(root, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	restored.SubData["subs/list.json"] = []byte("[2]")
	failed := errors.New("rollback")
	if err := restored.RestoreSubData(root, func() error { return failed }); !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if err := restored.LoadSubData(root); err != nil || string(restored.SubData["subs/list.json"]) != "[1]" {
		t.Fatal(err)
	}
	restored.SubData["../outside"] = nil
	if err := restored.RestoreSubData(root, func() error { return nil }); err == nil {
		t.Fatal("accepted unsafe path")
	}
}
