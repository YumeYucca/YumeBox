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

package geo

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStageUpgradesBundledWithoutDowngradingUserUpdate(t *testing.T) {
	root := t.TempDir()
	assets := t.TempDir()
	geoDir := filepath.Join(assets, "geo")
	if err := os.MkdirAll(geoDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range Names {
		if err := os.WriteFile(filepath.Join(geoDir, name), []byte("v1-"+name), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	mgr := Manager{Root: root, Assets: assets}
	if err := mgr.Stage(); err != nil {
		t.Fatalf("initial Stage failed: %v", err)
	}

	// Simulate user manually updating geosite.dat while leaving geoip.metadb bundled.
	userFile := filepath.Join(root, RuntimeName("geosite.dat"))
	if err := os.WriteFile(userFile, []byte("user-downloaded-geosite"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Simulate app upgrade shipping v2 bundled Geo DBs with a newer mtime.
	future := time.Now().Add(time.Hour)
	for _, name := range Names {
		p := filepath.Join(geoDir, name)
		if err := os.WriteFile(p, []byte("v2-"+name), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, future, future)
	}

	if err := mgr.Stage(); err != nil {
		t.Fatalf("upgrade Stage failed: %v", err)
	}

	// Unmodified geoip.metadb must upgrade to v2.
	gotGeoIP, err := os.ReadFile(filepath.Join(root, RuntimeName("geoip.metadb")))
	if err != nil || string(gotGeoIP) != "v2-geoip.metadb" {
		t.Fatalf("geoip.metadb = %q (err=%v), want v2-geoip.metadb", string(gotGeoIP), err)
	}
	// User-updated geosite.dat must NOT be downgraded to v2 bundled data.
	gotGeosite, err := os.ReadFile(userFile)
	if err != nil || string(gotGeosite) != "user-downloaded-geosite" {
		t.Fatalf("geosite.dat = %q (err=%v), want user-downloaded-geosite", string(gotGeosite), err)
	}
}
