// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"os"
	"os/exec"
	"testing"
)

func TestKDELease(t *testing.T) {
	for _, name := range []string{"dbus-run-session", "dbus-send", "kwriteconfig6", "kreadconfig6"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(name)
		}
	}
	if os.Getenv("YUMEBOX_KDE_TEST") != "child" {
		path, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		root := t.TempDir()
		cmd := exec.CommandContext(t.Context(), "dbus-run-session", "--", path, "-test.run=^TestKDELease$")
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "XDG_CONFIG_HOME=" + root, "XDG_RUNTIME_DIR=" + root, "XDG_DATA_HOME=" + root, "XDG_CURRENT_DESKTOP=KDE", "YUMEBOX_KDE_TEST=child"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		return
	}
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	ctx := t.Context()
	proxy := Proxy{Root: root}
	lease, _ := makeLease("kde", 7890)
	if err := lease.write(ctx, lease.Changes[0], "http://example.org 1234"); err != nil {
		t.Fatal(err)
	}
	if err := proxy.Apply(ctx, 7890); err != nil {
		t.Fatal(err)
	}
	if !proxy.Pending() {
		t.Fatal("missing lease")
	}
	if err := proxy.Apply(ctx, 8888); err == nil {
		t.Fatal("overwrote outstanding lease")
	}
	if err := lease.write(ctx, lease.Changes[1], "http://localhost 5555"); err != nil {
		t.Fatal(err)
	}
	if err := (Proxy{Root: root}).Restore(ctx); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"http://example.org 1234", "http://localhost 5555", missing, missing} {
		if got, err := lease.read(ctx, lease.Changes[i]); err != nil || got != want {
			t.Errorf("%s = %q, want %q (%v)", lease.Changes[i].Key, got, want, err)
		}
	}
	if proxy.Pending() {
		t.Fatal("lease not cleared")
	}
}
