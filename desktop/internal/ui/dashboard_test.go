// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"bytes"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/automation"
	"github.com/YumeYucca/YumeBox-Desktop/internal/backup"
	"github.com/YumeYucca/YumeBox-Desktop/internal/kernel"
	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	"github.com/egoist/mygo/ui"
)

func dashboard(t *testing.T, w, h float32) (*workspace, *ui.Tester) {
	t.Helper()
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, err := openWorkspace(db, os.Getenv("YUME_TEST_ASSETS"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := a.cfg.Peek()
	cfg.Language = "Zh"
	cfg.Network = platform.CoreOnly
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Port = socket.Addr().(*net.TCPAddr).Port
	socket.Close()
	a.cfg.Set(cfg)
	window := ui.NewTester(a.mountDashboard, w, h)
	t.Cleanup(func() { a.close(); window.Close() })
	return a, window
}

func render(t *testing.T, window *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("YUME_RENDER_DIR")
	if dir == "" {
		return
	}
	window.Advance(300 * time.Millisecond)
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, window.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardLayout(t *testing.T) {
	for _, width := range []float32{1180, 940, 670} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			_, window := dashboard(t, width, 760)
			render(t, window, fmt.Sprintf("home-%.0f", width))
			click(t, window, "导入配置")
			if !window.HasText("原始配置") {
				t.Fatalf("import did not open editor: %q", window.Texts())
			}
			click(t, window, "取消")
			for _, label := range []string{"代理", "连接", "流量统计", "设置", "扩展资源", "首页"} {
				click(t, window, label)
			}
		})
	}
}

func TestDashboardLocal(t *testing.T) {
	if os.Getenv("YUME_TEST_ASSETS") == "" {
		t.Skip("requires desktop runtime assets")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Profile-Title", "YumeBox Test")
		w.Header().Set("Subscription-Userinfo", "upload=1024; download=1024; total=100000000")
		fmt.Fprintln(w, "mode: rule\nproxy-groups:\n  - name: Manual\n    type: select\n    proxies: [DIRECT, REJECT]\nrules:\n  - MATCH,DIRECT")
	}))
	defer server.Close()
	a, window := dashboard(t, 1180, 760)
	wait := func() {
		t.Helper()
		end := time.Now().Add(12 * time.Second)
		for a.busy.Peek() && time.Now().Before(end) {
			time.Sleep(10 * time.Millisecond)
			window.Frame()
		}
		window.Frame()
		if a.busy.Peek() || a.problem.Peek() != "" {
			t.Fatalf("%q", window.Texts())
		}
	}
	click(t, window, "导入配置")
	a.form.Peek().source.Set(server.URL)
	window.Frame()
	render(t, window, "editor")
	click(t, window, "编辑 YAML 与覆写")
	render(t, window, "documents")
	click(t, window, "订阅与来源")
	click(t, window, "校验预览")
	wait()
	view := a.form.Peek().preview.Peek()
	if view == nil || view.Original == "" || view.Final == "" {
		t.Fatal("no preview")
	}
	click(t, window, "返回编辑")
	click(t, window, "保存")
	wait()
	if !window.HasText("YumeBox Test") {
		t.Fatalf("import failed: %q", window.Texts())
	}
	render(t, window, "profiles")
	click(t, window, "代理")
	wait()
	if !a.local.Peek().Preview {
		t.Fatal("expected preview")
	}
	click(t, window, "首页")
	click(t, window, "启动代理")
	wait()
	if st := a.local.Peek(); st.Preview || st.Phase != engine.Running {
		t.Fatalf("wrong runtime phase %s", st.Phase)
	}
	render(t, window, "running")
	if os.Getenv("YUME_RENDER_DIR") != "" {
		renderLocalTraffic(t, a, window)
	}
	for _, page := range []string{"流量统计", "连接", "扩展资源"} {
		click(t, window, page)
		render(t, window, map[string]string{"流量统计": "traffic", "连接": "connections", "扩展资源": "resources"}[page])
	}
	click(t, window, "代理")
	render(t, window, "local-nodes")
	click(t, window, "切换到 REJECT")
	wait()
	if a.data.Peek().Proxies["Manual"].Now != "REJECT" {
		t.Fatal("node switch failed")
	}
	click(t, window, "首页")
	click(t, window, "停止代理")
	wait()
	if a.local.Peek().Phase != engine.Idle {
		t.Fatal("expected idle")
	}
}

func TestUpdateRollback(t *testing.T) {
	if os.Getenv("YUME_TEST_ASSETS") == "" {
		t.Skip("requires runtime")
	}
	var bad atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if bad.Load() {
			fmt.Fprintln(w, "[invalid]")
			return
		}
		fmt.Fprintln(w, "mode: direct")
	}))
	defer srv.Close()
	a, w := dashboard(t, 1180, 760)
	w.Frame()
	p := profile.New("update")
	p.Source = srv.URL
	p.Content = []byte("mode: rule\n")
	lib := profile.Library{}.With(p)
	if err := lib.Save(a.db); err != nil {
		t.Fatal(err)
	}
	a.library.Set(&lib)
	wait := func() {
		t.Helper()
		end := time.Now().Add(8 * time.Second)
		for a.busy.Peek() && time.Now().Before(end) {
			time.Sleep(time.Millisecond * 10)
			w.Frame()
		}
		if a.busy.Peek() {
			t.Fatal("job timeout")
		}
	}
	a.start(false)
	wait()
	st := a.local.Peek()
	if st.Phase != engine.Running {
		t.Fatal(a.problem.Peek())
	}
	bad.Store(true)
	a.update(p)
	wait()
	if a.problem.Peek() == "" || a.local.Peek().Generation != st.Generation {
		t.Fatal("bad update committed")
	}
	var saved profile.Library
	if err := a.db.Load("profiles", &saved); err != nil {
		t.Fatal(err)
	}
	got, _ := saved.Current()
	if !bytes.Equal(got.Content, p.Content) {
		t.Fatal("old content lost")
	}
	bad.Store(false)
	a.update(p)
	wait()
	if a.problem.Peek() != "" || a.data.Peek().Mode != "direct" || a.local.Peek().Endpoint != st.Endpoint {
		t.Fatal("retry failed", a.problem.Peek())
	}
}

func TestRemoteRecovery(t *testing.T) {
	if os.Getenv("YUME_TEST_ASSETS") == "" {
		t.Skip("requires runtime")
	}
	a, w := dashboard(t, 1180, 760)
	w.Frame()
	first := profile.New("initial")
	first.Content = []byte("mode: rule")
	second := first.Clone()
	lib := profile.Library{}.With(first).With(second)
	a.library.Set(&lib)
	a.start(false)
	waitForRequest(t, w, a)
	before := a.local.Peek()
	if before.Phase != engine.Running {
		t.Fatal(a.problem.Peek())
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"version":"test","mode":"rule","proxies":{}}`)
	}))
	defer srv.Close()
	a.address.Set(srv.URL)
	a.attachRemote()
	waitForRequest(t, w, a)
	if !a.remote.Peek() {
		t.Fatal(a.problem.Peek())
	}
	a.applyNetwork(automation.Rule{Action: automation.Start, Profile: second.ID})
	if !a.remote.Peek() || a.busy.Peek() {
		t.Fatal("automation overrode remote session")
	}
	other := lib
	other.Active = second.ID
	a.library.Set(&other)
	cfg := a.cfg.Peek()
	cfg.Port = 1
	a.cfg.Set(cfg)
	srv.Close()
	for n := 1; n <= 4; n++ {
		a.tick(time.Now())
		deadline := time.Now().Add(time.Second)
		for a.polling && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
			w.Frame()
		}
		if a.remote.Peek() != (n < 4) {
			t.Fatalf("unexpected session after %d misses", n)
		}
	}
	waitForRequest(t, w, a)
	after := a.local.Peek()
	if after.Phase != engine.Running || after.ProfileID != first.ID || after.Port != before.Port || a.library.Peek().Active != first.ID {
		t.Fatal("wrong restored state", a.problem.Peek())
	}
}

func TestRestoreWorkspace(t *testing.T) {
	if os.Getenv("YUME_TEST_ASSETS") == "" {
		t.Skip("requires runtime")
	}
	a, w := dashboard(t, 1180, 760)
	w.Frame()
	p := profile.New("restore")
	p.Content = []byte("mode: rule")
	cfg := storage.Defaults()
	cfg.Quote = "new quote"
	cfg.Theme = "深色"
	b := backup.Capture(profile.Library{}.With(p), cfg, []backend{{ID: "test", Name: "local", Endpoint: "https://[::1]:443"}}, automation.Policy{})
	b.Wallpaper = wallpaperJPG
	a.restore(b, false)
	waitForRequest(t, w, a)
	if a.cfg.Peek().Quote != cfg.Quote || a.cfg.Peek().Network != platform.CoreOnly || a.cfg.Peek().Wallpaper == "" || len(*a.backends.Peek()) != 1 {
		t.Fatal(a.problem.Peek())
	}
	var previous backup.Bundle
	if err := a.db.Load("before-restore", &previous); err != nil || previous.Appearance == nil {
		t.Fatal(err)
	}
	a.restore(previous, false)
	waitForRequest(t, w, a)
	if len(a.library.Peek().Profiles) != 0 || a.cfg.Peek().Wallpaper != "" || len(*a.backends.Peek()) != 0 {
		t.Fatal(a.problem.Peek())
	}
}

func TestDashboardAppearance(t *testing.T) {
	a, w := dashboard(t, 1180, 760)
	click(t, w, "主题与首页")
	render(t, w, "appearance")
	preview := w.Image()
	if preview.At(380, 325) == preview.At(460, 325) && preview.At(380, 325) == preview.At(510, 340) {
		t.Fatal("missing wallpaper preview")
	}
	click(t, w, "原版")
	click(t, w, "保存设置")
	waitForRequest(t, w, a)
	var cfg storage.Settings
	if err := a.db.Load("settings", &cfg); err != nil || cfg.Source != "moe" || cfg.BiasY != -.58 || a.picture.Peek() != wallpaper {
		t.Fatalf("appearance lost: %v %v", err, a.problem.Peek())
	}
	cfg.Theme = "深色"
	cfg.Classic = true
	cfg.Language = "Ja"
	a.theme(cfg)
	a.cfg.Set(cfg)
	a.navigate("首页")
	w.Frame()
	if !w.HasText("ホーム") {
		t.Fatalf("language not applied: %q", w.Texts())
	}
	render(t, w, "classic-dark")
}

func TestDashboardKernelSettings(t *testing.T) {
	a, window := dashboard(t, 1180, 760)
	a.settingsTab.Set("内核管理")
	a.navigate("设置")
	window.Frame()
	render(t, window, "kernels")
	if !window.HasText("Mihomo Alpha · 148bb6b3") {
		t.Fatal(window.Texts())
	}
}

func TestDashboardCompactMotion(t *testing.T) {
	a, w := dashboard(t, 650, 550)
	cfg := a.cfg.Peek()
	cfg.Still = true
	cfg.Theme = "深色"
	cfg.Language = "En"
	a.theme(cfg)
	a.cfg.Set(cfg)
	w.Frame()
	render(t, w, "compact-night")
	click(t, w, "Import profile")
	click(t, w, "Cancel")
	click(t, w, "Home")
	a.notice.Set("Saved")
	w.Frame()
	w.Advance(5 * time.Second)
	if a.notice.Peek() != "" {
		t.Fatal("toast did not expire")
	}
}

func TestKDEWallChange(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("KDE wallpaper integration requires Linux")
	}
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	path := filepath.Join(root, "image.jpg")
	if err := os.WriteFile(path, wallpaperJPG, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "plasma-org.kde.plasma.desktop-appletsrc"), []byte("[Containments][1][Wallpaper][org.kde.image][General]\nImage=file://"+path+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	stamp, pic := changedWallpaper(t.Context(), wallpaperStamp{})
	if pic == nil {
		t.Fatal("missing system picture")
	}
	if _, pic = changedWallpaper(t.Context(), stamp); pic != nil {
		t.Fatal("unchanged image decoded again")
	}
	if err := os.WriteFile(path, skyImage, 0600); err != nil {
		t.Fatal(err)
	}
	if _, pic = changedWallpaper(t.Context(), stamp); pic == nil {
		t.Fatal("replacement not detected")
	}
}

// Render actual mixed-port samples against a loopback fixture. Only the test
// process uses this transport, independent of desktop proxy preferences.
func renderLocalTraffic(t *testing.T, a *workspace, window *ui.Tester) {
	t.Helper()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			return
		}
		size := r.ContentLength * 3
		if size > 0 && size < 8<<20 {
			w.Write(make([]byte, size))
		}
	}))
	defer local.Close()
	address, err := url.Parse("http://" + endpointLabel(a.local.Peek()))
	if err != nil {
		t.Fatal(err)
	}
	transport := &http.Transport{Proxy: http.ProxyURL(address), DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	sample := func() {
		a.tick(time.Now())
		deadline := time.Now().Add(3 * time.Second)
		for a.polling && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond * 4)
			window.Frame()
		}
		if a.polling {
			t.Fatal("traffic sampler timed out")
		}
	}
	sample()
	for _, size := range []int{4, 8, 3, 7, 20, 48, 96, 71, 52, 28, 26, 12, 24, 9, 8, 42, 124, 100, 90, 50, 68, 35, 9, 8, 20, 21, 54, 43, 29, 19, 21, 16, 12, 29, 58, 51, 22, 5, 1, 4, 6, 12, 44, 61, 38} {
		resp, err := client.Post(local.URL, "application/octet-stream", bytes.NewReader(make([]byte, size<<10)))
		if err != nil {
			t.Fatal(err)
		}
		n, readErr := io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if readErr != nil || n != int64(3*size<<10) {
			t.Fatalf("loopback response: %v, %d", readErr, n)
		}
		time.Sleep(42 * time.Millisecond)
		sample()
	}
	if a.metrics.Peek().DownloadTotal == 0 {
		t.Fatal("no traffic counted")
	}
	render(t, window, "live-overview")
}

func TestRustDashboard(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("requires local kernel archives")
	}
	builds, err := kernel.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, build := range builds {
		if build.Runtime == kernel.Mihomo {
			continue
		}
		t.Run(build.ID, func(t *testing.T) {
			f, err := os.Open(filepath.Join(assets, build.Filename()))
			if os.IsNotExist(err) {
				t.Skip("missing optional " + build.Filename())
			}
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			a, w := dashboard(t, 1180, 760)
			if err = build.Install(t.Context(), a.db.Root, f); err != nil {
				t.Fatal(err)
			}
			p := profile.New("Moe")
			p.Content = []byte("mode: rule\nproxy-groups:\n  - name: Manual\n    type: select\n    proxies: [DIRECT, REJECT]\nrules: ['MATCH,DIRECT']\n")
			library := profile.Library{}.With(p)
			a.library.Set(&library)
			w.Frame()
			wait := func() {
				t.Helper()
				waitForRequest(t, w, a)
				if a.problem.Peek() != "" {
					t.Fatal(a.problem.Peek())
				}
			}
			a.switchKernel(build.ID)
			wait()
			click(t, w, "代理")
			wait()
			if !a.local.Peek().Preview || a.local.Peek().Kernel != build.ID {
				t.Fatal("preview did not use selected driver")
			}
			assertFree := func() {
				t.Helper()
				socket, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", a.cfg.Peek().Port))
				if err != nil {
					t.Fatal(err)
				}
				socket.Close()
			}
			assertFree()
			click(t, w, "首页")
			click(t, w, "启动代理")
			wait()
			state := a.local.Peek()
			if state.Preview || state.Kernel != build.ID || state.Phase != engine.Running || a.data.Peek() == nil {
				t.Fatal("startup failed")
			}
			target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
			defer target.Close()
			addr, err := url.Parse("http://" + endpointLabel(state))
			if err != nil {
				t.Fatal(err)
			}
			transport := &http.Transport{Proxy: http.ProxyURL(addr), DisableKeepAlives: true}
			defer transport.CloseIdleConnections()
			client := http.Client{Timeout: 3 * time.Second, Transport: transport}
			resp, err := client.Get(target.URL)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != 204 {
				t.Fatal(resp.Status)
			}
			click(t, w, "代理")
			click(t, w, "切换到 REJECT")
			wait()
			if a.data.Peek().Proxies["Manual"].Now != "REJECT" {
				t.Fatal("selection not applied")
			}
			click(t, w, "首页")
			render(t, w, string(build.Runtime))
			a.start(false)
			wait()
			if a.local.Peek().Generation == state.Generation || a.local.Peek().Kernel != build.ID {
				t.Fatal("restart failed")
			}
			a.switchKernel("")
			wait()
			if a.local.Peek().Kernel != "" || a.local.Peek().Phase != engine.Running {
				t.Fatal("rollback failed")
			}
			click(t, w, "停止代理")
			wait()
			assertFree()
		})
	}
}

func TestLocalizedSettings(t *testing.T) {
	for _, lang := range []string{"Zh", "ZhHant", "En", "Ja", "Ru"} {
		t.Run(lang, func(t *testing.T) {
			a, w := dashboard(t, 650, 550)
			cfg := a.cfg.Peek()
			cfg.Language = lang
			cfg.Theme = "深色"
			a.theme(cfg)
			a.cfg.Set(cfg)
			a.navigate("设置")
			for _, item := range settingsPages {
				a.settingsTab.Set(item.title)
				w.Frame()
				if !w.HasText(a.tr("设置")) {
					t.Fatalf("missing navigation: %v", w.Texts())
				}
				if lang == "Ru" && item.title == "主题与首页" {
					render(t, w, "compact-appearance-ru")
				}
				if lang == "En" && item.title == "备份与恢复" {
					render(t, w, "compact-backup-en")
				}
			}
		})
	}
}

func TestFastEditorNavigation(t *testing.T) {
	a, w := dashboard(t, 1180, 760)
	click(t, w, "导入配置")
	d := a.form.Peek()
	for range 4 {
		for _, part := range []struct {
			label   string
			section int
		}{{"原始配置", 1}, {"订阅与来源", 0}, {"本地附件", 2}, {"订阅与来源", 0}} {
			click(t, w, part.label)
			if d.section.Peek() != part.section {
				t.Fatalf("missed click: %s", part.label)
			}
		}
	}
}
