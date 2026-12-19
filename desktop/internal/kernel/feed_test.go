// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestSignedHTTPSFeed(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip()
	}
	old := online.Load()
	defer online.Store(old)
	root := t.TempDir()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	key := hex.EncodeToString(pub)
	builds, err := Catalog()
	if err != nil {
		t.Fatal(err)
	}
	next := builds[0]
	next.ID = "meta-test"
	builds = append(builds, next)
	envelope := func(rev int, expiry time.Time, tamper bool) []byte {
		doc, err := json.Marshal(map[string]any{"Revision": rev, "Expires": expiry, "Platform": "linux/amd64", "ABI": 1, "Builds": builds})
		if err != nil {
			t.Fatal(err)
		}
		sig := ed25519.Sign(priv, doc)
		if tamper {
			doc = append(doc, ' ')
		}
		raw, err := json.Marshal(signedIndex{doc, hex.EncodeToString(sig)})
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	expiry := time.Now().Add(time.Hour)
	first := envelope(3, expiry, false)
	bodies := make(chan []byte, 5)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(<-bodies) }))
	defer server.Close()
	update := func(body []byte) error {
		bodies <- body
		return updateFeed(t.Context(), root, server.Client(), server.URL, key)
	}
	if err := update(first); err != nil {
		t.Fatal(err)
	}
	if DriverFor(next.ID) != Mihomo {
		t.Fatal("new build not visible")
	}
	for _, invalid := range [][]byte{envelope(2, expiry, false), envelope(4, time.Now().Add(-time.Hour), false), envelope(5, expiry, true)} {
		if update(invalid) == nil {
			t.Fatal("invalid feed accepted")
		}
	}
	builds[0].Name = "replaced"
	if update(envelope(6, expiry, false)) == nil {
		t.Fatal("existing version changed")
	}
	saved, err := os.ReadFile(feedPath(root))
	if err != nil || !bytes.Equal(saved, first) || online.Load().revision != 3 {
		t.Fatal("last good index was lost")
	}
}
