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

package store

import (
	"crypto/sha256"
	"net/url"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestOverrideLibraryRoundTripsAcrossRestart(t *testing.T) {
	root := t.TempDir()
	db, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	before := model.Defaults()
	next := before
	next.DefaultOverride = "mode: rule"
	next.OverrideLibrary = next.OverrideLibrary.WithFiles(model.OverrideFile{
		ID: "script", Name: "fixture.js", Ext: "js", Content: "function main(p) { return p }",
	}).WithBindings("profile", []model.OverrideBinding{
		{ID: "script", Enabled: true}, {ID: "builtin-add-direct-rules"},
	})
	if err := db.SaveSettings(before, next); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	persisted, err := db.LoadSettings()
	if err != nil || persisted.DefaultOverride != next.DefaultOverride ||
		!reflect.DeepEqual(persisted.OverrideLibrary, next.OverrideLibrary) {
		t.Fatalf("override library or global default changed on reload: %+v, %v", persisted.OverrideLibrary, err)
	}
}

func TestStoreOpenBusyTimeoutAndUpsert(t *testing.T) {
	root := filepath.Join(t.TempDir(), "data #1 with spaces")
	s, err := Open(root)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer s.Close()

	var timeout int
	if err := s.db.QueryRow("PRAGMA busy_timeout").Scan(&timeout); err != nil {
		t.Fatalf("PRAGMA busy_timeout failed: %v", err)
	}
	if timeout != 5000 {
		t.Fatalf("busy_timeout = %d, want 5000", timeout)
	}

	p := model.Profile{
		ID:      "11111111-1111-4111-8111-111111111111",
		Name:    "First",
		Content: []byte("mode: rule\n"),
	}
	lib := model.Library{Active: p.ID, Profiles: []model.Profile{p}}
	if err := s.SaveProfiles(model.Library{}, lib); err != nil {
		t.Fatalf("initial SaveProfiles failed: %v", err)
	}
	// Passing stale empty previous must upsert instead of failing UNIQUE constraint.
	p.Name = "Updated"
	lib2 := model.Library{Active: p.ID, Profiles: []model.Profile{p}}
	if err := s.SaveProfiles(model.Library{}, lib2); err != nil {
		t.Fatalf("SaveProfiles with stale previous failed: %v", err)
	}
	loaded, err := s.LoadProfiles()
	if err != nil || len(loaded.Profiles) != 1 || loaded.Profiles[0].Name != "Updated" {
		t.Fatalf("unexpected loaded profiles: %+v, err=%v", loaded, err)
	}

	g := sha256.Sum256([]byte("group"))
	m := sha256.Sum256([]byte("member"))
	if err := s.SaveSelection(p.ID, g, m); err != nil {
		t.Fatalf("SaveSelection failed: %v", err)
	}
	sel, err := s.LoadSelections(p.ID)
	if err != nil || sel[g] != m {
		t.Fatalf("unexpected selections: %+v, err=%v", sel, err)
	}
}

func TestSQLiteURIOmitsHostForWindowsDrivePaths(t *testing.T) {
	got := (&url.URL{
		Scheme:   "file",
		OmitHost: true,
		Path:     "C:/Users/demo/yumebox.db",
		RawQuery: "_pragma=busy_timeout(5000)",
	}).String()
	want := "file:C:/Users/demo/yumebox.db?_pragma=busy_timeout(5000)"
	if got != want {
		t.Fatalf("Windows SQLite URI = %q, want %q", got, want)
	}
}
