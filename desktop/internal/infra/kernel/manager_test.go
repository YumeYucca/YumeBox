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

package kernel

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// Build a small native fixture with the same Go entry point as Mihomo so the
// catalog and archive tests don't need a network connection or a release build.
func mihomoFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/metacubex/mihomo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() { println(\"Mihomo Meta v1.0.0\") }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, BinaryName(model.KernelCustom))
	cmd := exec.CommandContext(t.Context(), "go", "build", "-ldflags=-s -w", "-o", path, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build test core: %v: %s", err, out)
	}
	return path
}

func TestManagerMultiKernelLifecycle(t *testing.T) {
	root := t.TempDir()
	assets := t.TempDir()
	alphaPath := filepath.Join(assets, BinaryName(model.KernelAlpha))
	if err := os.WriteFile(alphaPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var src string
	if dir := os.Getenv("YUMEBOX_TEST_CORE_DIR"); dir != "" {
		src = filepath.Join(dir, BinaryName(model.KernelAlpha))
	} else {
		src = mihomoFixture(t)
	}

	m := Manager{}
	if _, err := m.Executable(root, assets, model.KernelAlpha); err != nil {
		t.Fatalf("alpha executable should resolve: %v", err)
	}
	if _, err := m.Executable(root, assets, model.KernelRelease); err == nil {
		t.Fatal("missing release kernel should fail")
	}
	if err := m.Import(root, model.KernelAlpha, src); err == nil {
		t.Fatal("importing into bundled alpha slot must fail")
	}
	if err := m.Import(root, model.KernelRelease, src); err != nil {
		t.Fatalf("import release kernel: %v", err)
	}
	gotPath, err := m.Executable(root, assets, model.KernelRelease)
	if err != nil {
		t.Fatalf("release executable after import: %v", err)
	}
	if want := filepath.Join(UserDir(root), BinaryName(model.KernelRelease)); gotPath != want {
		t.Fatalf("Executable = %q, want %q", gotPath, want)
	}
	other, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Import(root, model.KernelRelease, other); !errors.Is(err, errNotMihomo) {
		t.Fatalf("unrelated Go program accepted as Mihomo: %v", err)
	}
	if _, err := m.Executable(root, assets, model.KernelRelease); err != nil {
		t.Fatalf("rejected replacement lost the installed core: %v", err)
	}

	// Finish probing before Remove: Windows locks a running executable.
	versionsMu.Lock()
	gen := versionGen[gotPath]
	versionsMu.Unlock()
	detectVersion(gotPath, model.KernelRelease, gen)
	list := m.List(root, assets)
	if len(list) != len(model.KnownKernels()) {
		t.Fatalf("List len = %d, want %d", len(list), len(model.KnownKernels()))
	}
	if !list[0].Available || list[1].Available || !list[2].Available || list[3].Available || list[4].Available {
		t.Fatalf("unexpected availability: %+v", list)
	}

	if err := m.Remove(root, model.KernelAlpha); err == nil {
		t.Fatal("removing bundled alpha must fail")
	}
	if err := m.Remove(root, model.KernelRelease); err != nil {
		t.Fatalf("remove release kernel: %v", err)
	}
	if _, err := m.Executable(root, assets, model.KernelRelease); err == nil {
		t.Fatal("release executable should fail after removal")
	}
}

func TestUnsupportedCustomCoreIsRemovableButNotSelectable(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(UserDir(root), 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(UserDir(root), BinaryName(model.KernelCustom))
	if err := os.WriteFile(path, []byte("Mihomo Meta v1.0.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := Manager{}
	if err := m.Import(root, model.KernelCustom, path); !errors.Is(err, errNotMihomo) {
		t.Fatalf("import accepted a banner instead of an executable: %v", err)
	}
	if _, err := m.Executable(root, "", model.KernelCustom); !errors.Is(err, errNotMihomo) {
		t.Fatalf("existing unsupported core resolved: %v", err)
	}
	for _, item := range m.List(root, "") {
		if item.ID == model.KernelCustom && item.Incompatible && !item.Available {
			if err := m.Remove(root, item.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("unsupported core not removed: %v", err)
			}
			return
		}
	}
	t.Fatal("expected a disabled custom core in the catalog")
}

func TestParseChecksumAndArchiveExtract(t *testing.T) {
	checksums := "aaa111  ./mihomo-linux-amd64-alpha-1234.gz\nbbb222  ./mihomo-windows-amd64-alpha-1234.zip\n"
	if got := parseChecksum(checksums, "mihomo-linux-amd64-alpha-1234.gz"); got != "aaa111" {
		t.Fatalf("parseChecksum gz = %q, want aaa111", got)
	}
	if got := parseChecksum(checksums, "mihomo-windows-amd64-alpha-1234.zip"); got != "bbb222" {
		t.Fatalf("parseChecksum zip = %q, want bbb222", got)
	}

	binary, err := os.ReadFile(mihomoFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gzPath := filepath.Join(dir, "core.gz")
	f, err := os.Create(gzPath)
	if err != nil {
		t.Fatal(err)
	}
	gw := gzip.NewWriter(f)
	_, _ = gw.Write(binary)
	_ = gw.Close()
	_ = f.Close()

	outGz := filepath.Join(dir, "mihomo-release")
	if err := extractKernelArchive(gzPath, "mihomo-linux-amd64-v1.gz", outGz); err != nil {
		t.Fatalf("extractGzip failed: %v", err)
	}
	got, err := os.ReadFile(outGz)
	if err != nil || !bytes.Equal(got, binary) {
		t.Fatalf("gzip did not preserve the binary: %v", err)
	}

	zipPath := filepath.Join(dir, "core.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("mihomo-windows-amd64.exe")
	_, _ = w.Write(binary)
	_ = zw.Close()
	_ = zf.Close()

	outZip := filepath.Join(dir, "mihomo-release.exe")
	if err := extractKernelArchive(zipPath, "mihomo-windows-amd64-v1.zip", outZip); err != nil {
		t.Fatalf("extractZipBinary failed: %v", err)
	}
	got, err = os.ReadFile(outZip)
	if err != nil || !bytes.Equal(got, binary) {
		t.Fatalf("zip did not preserve the binary: %v", err)
	}

	bad := filepath.Join(dir, "bad.gz")
	var archive bytes.Buffer
	gw = gzip.NewWriter(&archive)
	_, _ = gw.Write([]byte("unexpected executable"))
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, archive.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := extractKernelArchive(bad, "mihomo.gz", outGz); !errors.Is(err, errNotMihomo) {
		t.Fatalf("unexpected archive error: %v", err)
	}
	if got, err := os.ReadFile(outGz); err != nil || !bytes.Equal(got, binary) {
		t.Fatalf("invalid update replaced the installed core: %v", err)
	}
}
