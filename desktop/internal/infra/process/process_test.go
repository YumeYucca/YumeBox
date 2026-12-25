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

package process

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseProcArgs2ExecPath(t *testing.T) {
	payload := append([]byte{0x02, 0x00, 0x00, 0x00}, []byte("/Applications/YumeBox.app/Contents/Resources/mihomo-alpha\x00\x00argv0\x00")...)
	if got := parseProcArgs2ExecPath(payload); got != "/Applications/YumeBox.app/Contents/Resources/mihomo-alpha" {
		t.Fatalf("parseProcArgs2ExecPath() = %q", got)
	}
	if got := parseProcArgs2ExecPath([]byte{1, 2, 3}); got != "" {
		t.Fatalf("short payload = %q, want empty", got)
	}
	if got := parseProcArgs2ExecPath([]byte{1, 0, 0, 0, 0}); got != "" {
		t.Fatalf("empty exec path = %q, want empty", got)
	}
}

func TestSameExecutablePath(t *testing.T) {
	dir := t.TempDir()
	realBin := filepath.Join(dir, "mihomo-alpha")
	if err := os.WriteFile(realBin, []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	linkBin := filepath.Join(dir, "mihomo-link")
	if err := os.Symlink(realBin, linkBin); err != nil {
		t.Fatal(err)
	}
	if !sameExecutablePath(realBin, realBin) {
		t.Fatal("expected identical paths to match")
	}
	if !sameExecutablePath(linkBin, realBin) {
		t.Fatal("expected symlink to target executable to match")
	}
	if sameExecutablePath(realBin, filepath.Join(dir, "other")) {
		t.Fatal("expected different paths not to match")
	}
	if sameExecutablePath("", realBin) {
		t.Fatal("expected empty path not to match")
	}
}
