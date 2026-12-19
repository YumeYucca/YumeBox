// SPDX-License-Identifier: AGPL-3.0-only
package substore

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestService(t *testing.T) {
	assets := os.Getenv("YUME_SUBSTORE_ASSETS")
	if assets == "" {
		t.Skip("requires pinned frontend and backend artifacts")
	}
	s := &Service{Root: t.TempDir()}
	for _, r := range releases {
		file, err := os.Open(filepath.Join(assets, r.filename))
		if err != nil {
			t.Fatal(err)
		}
		err = r.install(s.Root, file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err = r.install(s.Root, strings.NewReader("invalid")); err == nil {
			t.Fatal("accepted invalid replacement")
		}
	}
	cfg := Defaults()
	if err := s.Start(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	if !s.Running() {
		t.Fatal("service exited early")
	}
	s.Stop()
	for _, addr := range []string{"127.0.0.1:8080", "127.0.0.1:8081"} {
		socket, err := net.Listen("tcp4", addr)
		if err != nil {
			t.Fatal(err)
		}
		socket.Close()
	}
	if s.Running() {
		t.Fatal("still running")
	}
}
