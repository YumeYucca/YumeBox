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

package platform

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRestoreRemovesCorruptLease(t *testing.T) {
	root := t.TempDir()
	p := Proxy{Root: root}
	if err := os.WriteFile(filepath.Join(root, "proxy-lease.json"), []byte("{corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !p.Pending() {
		t.Fatal("expected Pending() to be true before Restore")
	}
	if err := p.Restore(context.Background()); err == nil {
		t.Fatal("expected unmarshal error from corrupt lease")
	}
	if p.Pending() {
		t.Fatal("expected corrupt lease to be removed so Pending() becomes false")
	}
}
