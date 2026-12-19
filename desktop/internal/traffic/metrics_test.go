// SPDX-License-Identifier: AGPL-3.0-only

package traffic

import (
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/connection"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
)

func TestTrafficOwnership(t *testing.T) {
	db, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	old := &Metrics{Sampled: time.Now().Add(-time.Second), UploadTotal: 101, DownloadTotal: 102, Connections: []connection.Record{{ID: "a", Upload: 15, Download: 20}, {ID: "closed"}}}
	next := &Metrics{UploadTotal: 151, DownloadTotal: 202, Connections: []connection.Record{{ID: "a", Upload: 25, Download: 60, Chains: []string{"JP", "Manual"}}}}
	next.Connections[0].Metadata.Process = "example"
	next.Compare(old)
	if err = db.RecordTraffic("local", 50, 100, next.Attribution(old)); err != nil {
		t.Fatal(err)
	}
	if len(next.Closed) != 1 || next.Closed[0].ID != "closed" {
		t.Fatal("closed history missing")
	}
	list, err := db.Breakdown("local", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 4 {
		t.Fatal(list)
	}
	for _, v := range list {
		if v.Name == "未归属" && (v.Up != 40 || v.Down != 60) {
			t.Fatal(v)
		}
		if v.Name != "未归属" && (v.Up != 10 || v.Down != 40) {
			t.Fatal(v)
		}
	}
	other, err := db.Breakdown("remote", 1)
	if err != nil || len(other) != 0 {
		t.Fatal("backend isolation")
	}
	reset := &Metrics{UploadTotal: 3, DownloadTotal: 4}
	reset.Compare(next)
	if reset.Up != 0 || reset.Down != 0 {
		t.Fatal("counter reset")
	}
}
