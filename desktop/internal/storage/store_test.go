// SPDX-License-Identifier: AGPL-3.0-only
package storage

import (
	"context"
	"testing"
)

func TestSnapshot(t *testing.T) {
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.Save("profiles", "old"); err != nil {
		t.Fatal(err)
	}
	if err = db.Restore(t.Context(), "old", "new", Defaults(), "backend", "wifi"); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err = db.Restore(ctx, "discard", "discard", Settings{}, nil, nil); err == nil {
		t.Fatal("committed cancelled transaction")
	}
	if err = db.Restore(t.Context(), "discard", "discard", Settings{}, "discard", make(chan int)); err == nil {
		t.Fatal("expected rollback on encoding failure")
	}
	for k, v := range map[string]string{"profiles": "new", "before-restore": "old", "wifi": "wifi", "backends": "backend"} {
		var got string
		if err = db.Load(k, &got); err != nil || got != v {
			t.Fatalf("%s = %s, %v", k, got, err)
		}
	}
}
