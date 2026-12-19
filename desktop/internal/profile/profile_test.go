// SPDX-License-Identifier: AGPL-3.0-only
package profile

import (
	"fmt"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestQR(t *testing.T) {
	url := "https://example.org/sub?a=1&b=2"
	matrix, err := qrcode.NewQRCodeWriter().EncodeWithoutHint(url, gozxing.BarcodeFormat_QR_CODE, 260, 260)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "code.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, matrix); err != nil {
		t.Fatal(err)
	}
	f.Close()
	actual, err := ReadQR(path)
	if err != nil || actual != url {
		t.Fatalf("invalid QR %v", err)
	}
}
func TestFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "test" {
			t.Error("agent missing")
		}
		w.Header().Set("Profile-Title", "base64:5rWL6K+V")
		w.Header().Set("Profile-Update-Interval", "12")
		w.Header().Set("Subscription-Userinfo", "upload=1; download=2; total=10; expire=2000000000")
		fmt.Fprintln(w, "mode: rule")
	}))
	defer server.Close()
	p := New("")
	p.Source = server.URL
	p.UserAgent = "test"
	got, err := Fetch(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "测试" || got.Expire != 2000000000000 || got.Total != 10 || got.Interval != 43200000 || got.Upload != 1 || got.Download != 2 {
		t.Fatal("invalid subscription fields")
	}
}
