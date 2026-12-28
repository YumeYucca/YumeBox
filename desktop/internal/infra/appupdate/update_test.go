//go:build !js

package appupdate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

const nightly = `{"schemaVersion":1,"channel":"nightly","versionName":"1.1.0-n.1234abcd","versionCode":5900,"notes":"- Desktop fix\n","releaseUrl":"https://github.com/YumeYucca/YumeBox/releases/tag/pre-release","archives":{"darwin-arm64":{"url":"https://github.com/YumeYucca/YumeBox/releases/download/pre-release/YumeBox-macos-arm64-261229.5900.tar.gz","size":123,"signature2":"signature"}}}`

func TestMyGoSource(t *testing.T) {
	r, src, err := parse([]byte(nightly), Nightly, "darwin", "arm64")
	if err != nil || r.Notes != "- Desktop fix" || src.Version != "1.1.0.5900" {
		t.Fatalf("%+v %+v %v", r, src, err)
	}
	body, err := src.Manifest(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	var data map[string]any
	if err := json.NewDecoder(body).Decode(&data); err != nil || data["version"] != src.Version || data["signature2"] != "signature" || data["url"] != src.URL || data["size"] != float64(123) {
		t.Fatalf("invalid MyGo manifest %v: %v", data, err)
	}
	if _, err := src.Open(t.Context(), "https://example.com/other"); err == nil {
		t.Fatal("accepted unrelated URL")
	}
	for _, bad := range []string{
		strings.Replace(nightly, "nightly", "stable", 1), strings.Replace(nightly, "darwin-arm64", "linux-amd64", 1),
		strings.Replace(nightly, "261229.5900", "261229.5899", 1), strings.ReplaceAll(nightly, "github.com", "example.com"),
		strings.Replace(nightly, `"signature"`, `""`, 1), strings.Replace(nightly, "123,", "0,", 1),
		nightly + strings.Repeat(" ", maxManifest),
	} {
		if _, _, err := parse([]byte(bad), Nightly, "darwin", "arm64"); err == nil {
			t.Error("accepted invalid desktop manifest")
		}
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCheckByBuildNumber(t *testing.T) {
	build := Build{VersionCode: 5900, UpdateChannel: Nightly}
	if build.Channel("") != Nightly || build.Channel(Stable) != Stable || build.Channel("unknown") != Nightly {
		t.Fatal("channel mismatch")
	}
	previous := client
	t.Cleanup(func() { client = previous })
	client = &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != gateway+Stable {
			t.Fatalf("unexpected request: %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"schemaVersion":1,"channel":"stable","versionCode":5900,"versionName":"1.1.0","releaseUrl":"https://github.com/YumeYucca/YumeBox/releases/tag/v1.1.0","notes":"Stable notes"}`))}, nil
	})}
	for _, code := range []int{5899, 5900, 5901} {
		build.VersionCode = code
		r, err := build.Check(t.Context(), Stable)
		if err != nil || (r != nil) != (code < 5900) || (r != nil && (r.Notes != "Stable notes" || r.Update != nil)) {
			t.Fatalf("code %d: %+v %v", code, r, err)
		}
	}
}

func TestRetiredArchive(t *testing.T) {
	previous := client
	t.Cleanup(func() { client = previous })
	client = &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 410, Body: http.NoBody}, nil
	})}
	if _, err := get(context.Background(), "https://github.com/retired", 10); !errors.Is(err, ErrRetired) {
		t.Fatal(err)
	}
}
