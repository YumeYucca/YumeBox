// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
)

func TestCoreCrashRecovery(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("requires runtime")
	}
	for _, program := range []string{"kwriteconfig6", "kreadconfig6", "dbus-run-session", "dbus-send"} {
		if _, err := exec.LookPath(program); err != nil {
			t.Skip(program)
		}
	}
	if os.Getenv("YUMEBOX_CRASH_TEST") != "child" {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		root := t.TempDir()
		cmd := exec.CommandContext(t.Context(), "dbus-run-session", "--", exe, "-test.run=^TestCoreCrashRecovery$")
		cmd.Env = []string{"YUMEBOX_CRASH_TEST=child", "PATH=" + os.Getenv("PATH"), "XDG_RUNTIME_DIR=" + root, "XDG_CONFIG_HOME=" + root, "XDG_DATA_HOME=" + root, "YUME_TEST_ASSETS=" + assets}
		if result, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", result, err)
		}
		return
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	p := profile.New("crash")
	p.Content = []byte("mode: direct\n")
	cfg := storage.Defaults()
	cfg.Port, _ = available(0)
	r := New(t.TempDir(), assets)
	t.Cleanup(func() { r.Stop() })
	if _, err := r.Start(ctx, p, "", cfg, false); err != nil {
		t.Fatal(err)
	}
	if !r.Proxy.Pending() {
		t.Fatal("no lease")
	}
	if err := r.current.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	for r.Snapshot().Phase != Failed && ctx.Err() == nil {
		time.Sleep(20 * time.Millisecond)
	}
	if ctx.Err() != nil || r.Proxy.Pending() {
		t.Fatal("proxy not restored after crash")
	}
	if _, err := r.Start(ctx, p, "", cfg, false); err != nil {
		t.Fatal(err)
	}
	if err := r.Stop(); err != nil || r.Proxy.Pending() {
		t.Fatal("stop after restart", err)
	}
}
