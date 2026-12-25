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
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestManagerMultiKernelLifecycle(t *testing.T) {
	root := t.TempDir()
	assets := t.TempDir()
	alphaPath := filepath.Join(assets, BinaryName(model.KernelAlpha))
	if err := os.WriteFile(alphaPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "custom-mihomo")
	if err := os.WriteFile(src, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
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

func TestParseChecksumAndArchiveExtract(t *testing.T) {
	checksums := "aaa111  ./mihomo-linux-amd64-alpha-1234.gz\nbbb222  ./mihomo-windows-amd64-alpha-1234.zip\n"
	if got := parseChecksum(checksums, "mihomo-linux-amd64-alpha-1234.gz"); got != "aaa111" {
		t.Fatalf("parseChecksum gz = %q, want aaa111", got)
	}
	if got := parseChecksum(checksums, "mihomo-windows-amd64-alpha-1234.zip"); got != "bbb222" {
		t.Fatalf("parseChecksum zip = %q, want bbb222", got)
	}

	dir := t.TempDir()
	gzPath := filepath.Join(dir, "core.gz")
	f, err := os.Create(gzPath)
	if err != nil {
		t.Fatal(err)
	}
	gw := gzip.NewWriter(f)
	_, _ = gw.Write([]byte("fake-elf-binary"))
	_ = gw.Close()
	_ = f.Close()

	outGz := filepath.Join(dir, "mihomo-release")
	if err := extractKernelArchive(gzPath, "mihomo-linux-amd64-v1.gz", outGz); err != nil {
		t.Fatalf("extractGzip failed: %v", err)
	}
	got, err := os.ReadFile(outGz)
	if err != nil || string(got) != "fake-elf-binary" {
		t.Fatalf("extracted gz = %q err=%v", got, err)
	}

	zipPath := filepath.Join(dir, "core.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("mihomo-windows-amd64.exe")
	_, _ = w.Write([]byte("fake-pe-binary"))
	_ = zw.Close()
	_ = zf.Close()

	outZip := filepath.Join(dir, "mihomo-release.exe")
	if err := extractKernelArchive(zipPath, "mihomo-windows-amd64-v1.zip", outZip); err != nil {
		t.Fatalf("extractZipBinary failed: %v", err)
	}
	got, err = os.ReadFile(outZip)
	if err != nil || string(got) != "fake-pe-binary" {
		t.Fatalf("extracted zip = %q err=%v", got, err)
	}
}
