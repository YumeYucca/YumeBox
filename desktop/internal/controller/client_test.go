// SPDX-License-Identifier: AGPL-3.0-only

package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProviderPathsAndConnectionScope(t *testing.T) {
	paths := make(chan string, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.Method + " " + r.URL.EscapedPath()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	c, err := New(server.URL+"/api/", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.UpdateProvider(t.Context(), "rules", "a/b"); err != nil {
		t.Fatal(err)
	}
	if err := c.CloseConnection(t.Context(), "a/b"); err != nil {
		t.Fatal(err)
	}
	if err := c.CloseConnection(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"PUT /api/providers/rules/a%2Fb", "DELETE /api/connections/a%2Fb", "DELETE /api/connections"} {
		if got := <-paths; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
