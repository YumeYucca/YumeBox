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
	"errors"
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

func TestRestoreContinuesWhenOneRASConnectionCannotBeRead(t *testing.T) {
	lease := Lease{Backend: "wininet", Changes: []Setting{
		{Key: "LAN", Old: "original LAN", Applied: "our LAN"},
		{Key: "RAS", Group: "bad", Old: "original bad", Applied: "our bad"},
		{Key: "RAS", Group: "good", Old: "original good", Applied: "our good"},
	}}
	values := map[string]string{"": "our LAN", "bad": "our bad", "good": "our good"}
	failure := errors.New("connection unavailable")
	read := func(_ context.Context, setting Setting) (string, error) {
		if setting.Group == "bad" {
			return "", failure
		}
		return values[setting.Group], nil
	}
	write := func(_ context.Context, setting Setting, value string) error {
		values[setting.Group] = value
		return nil
	}
	if err := lease.restoreSettings(t.Context(), false, read, write); !errors.Is(err, failure) {
		t.Fatalf("expected the failed connection to be reported, got %v", err)
	}
	if values[""] != "original LAN" || values["good"] != "original good" || values["bad"] != "our bad" {
		t.Fatalf("unexpected partial restoration: %v", values)
	}
}
