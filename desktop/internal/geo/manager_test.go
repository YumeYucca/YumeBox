// SPDX-License-Identifier: AGPL-3.0-only
package geo

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateAndRevert(t *testing.T) {
	m := Manager{Root: t.TempDir(), Assets: t.TempDir()}
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(m.Assets, "geo"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range Names {
		if err := os.WriteFile(filepath.Join(m.Assets, "geo", name), []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	asset := Asset{Name: Names[0], Size: 3, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("new")))}
	check := func(want string) {
		t.Helper()
		if err := m.Stage(home); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(home, asset.Name))
		if err != nil || string(data) != want {
			t.Fatalf("%s %v", data, err)
		}
	}
	check("old")
	if err := m.install(t.Context(), asset, strings.NewReader("new")); err != nil {
		t.Fatal(err)
	}
	check("new")
	for _, data := range []string{"bad", "ne", "newextra"} {
		if m.install(t.Context(), asset, strings.NewReader(data)) == nil {
			t.Fatal("bad input accepted")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if m.install(ctx, asset, strings.NewReader("new")) == nil {
		t.Fatal("cancel ignored")
	}
	check("new")
	if err := m.Reset(asset.Name); err != nil {
		t.Fatal(err)
	}
	check("old")
}
