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

//go:build linux

package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakePkexec(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "pkexec"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestPkexecArguments(t *testing.T) {
	fakePkexec(t, `printf '%s\n' "$@"`)
	root := t.TempDir()
	image := filepath.Join(root, "Yume Box.AppImage")
	mount := filepath.Join(root, ".mount_YumeBo123456")
	extracted := filepath.Join(root, "appimage_extracted_123456")
	for _, tc := range []struct{ name, dir, appDir, image, want string }{
		{"mounted", mount, mount, image, image},
		{"extracted", extracted, extracted, image, filepath.Join(extracted, "yumebox")},
		{"native", root, "", "", filepath.Join(root, "yumebox")},
		{"inherited", mount, mount + "other", image, filepath.Join(mount, "yumebox")},
		{"relative image", mount, mount, "other", filepath.Join(mount, "yumebox")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APPIMAGE", tc.image)
			t.Setenv("APPDIR", tc.appDir)
			args := []string{"--elevate", "install", "--data-root", filepath.Join(root, "user data")}
			got, err := elevateRun(t.Context(), filepath.Join(tc.dir, "yumebox"), args)
			want := strings.Join(append([]string{tc.want}, args...), "\n")
			if err != nil || got != want {
				t.Fatalf("got %q, %v, want %q", got, err, want)
			}
		})
	}
}

func TestPkexecFailure(t *testing.T) {
	fakePkexec(t, `echo 'Cannot execute: Permission denied' >&2
exit "$STATUS"`)
	m := NewManager(t.TempDir())
	t.Setenv("STATUS", "127")
	err := m.Uninstall(t.Context())
	if !errors.Is(err, ErrElevationDenied) || strings.Contains(err.Error(), ErrElevationDenied.Error()) ||
		strings.Count(err.Error(), "Cannot execute: Permission denied") != 1 {
		t.Fatalf("expected a non-retryable error with pkexec diagnostics, got %v", err)
	}
	t.Setenv("STATUS", "126")
	if err := m.Uninstall(t.Context()); err != ErrElevationCanceled {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
