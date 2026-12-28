//go:build !js

// Package appupdate bridges YumeBox's rolling release channels to MyGo's signed updater.
package appupdate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"
)

const (
	Stable      = "stable"
	Nightly     = "nightly"
	releases    = "https://github.com/YumeYucca/YumeBox/releases"
	gateway     = "https://update.yumebox.yumeyuka.moe/api/downloads?asset=desktop.json&output=redirect&channel="
	maxManifest = 1 << 20
)

var (
	// MyGo's source is process-wide. A cancelled check may overlap a channel change.
	sourceMu    sync.Mutex
	ErrRetired  = errors.New("desktop package no longer available")
	stableName  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	nightlyName = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+-n\.[0-9a-f]{8}$`)
	client      = &http.Client{Transport: netproxy.Transport(), CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) >= 10 {
			return errors.New("invalid update redirect")
		}
		return nil
	}}
)

type Build struct {
	Version, VersionName, UpdateChannel string
	VersionCode                         int
}

func (b Build) Label() string { return fmt.Sprintf("%s (%d)", b.VersionName, b.VersionCode) }

func (b Build) Channel(preference string) string {
	if preference == Stable || preference == Nightly {
		return preference
	}
	return b.UpdateChannel
}

type Release struct {
	VersionName string
	VersionCode int
	Notes       string
	Update      *mygo.Update
}

type archive struct {
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	Signature string `json:"signature2"`
}

// Only hand MyGo the selected archive. Never forward extra URLs or delta metadata.
type source struct {
	archive
	Version string `json:"version"`
}

func (s source) Manifest(context.Context, bool) (io.ReadCloser, error) {
	data, err := json.Marshal(s)
	return io.NopCloser(bytes.NewReader(data)), err
}

func (s source) Open(ctx context.Context, url string) (io.ReadCloser, error) {
	if url != s.URL {
		return nil, errors.New("unexpected update archive")
	}
	return get(ctx, url, s.Size)
}

func get(ctx context.Context, url string, size int64) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "YumeBox")
	if size == 0 {
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Cache-Control", "no-cache")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK || (size > 0 && resp.ContentLength >= 0 && resp.ContentLength != size) {
		resp.Body.Close()
		if size > 0 && (resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone) {
			return nil, ErrRetired
		}
		return nil, fmt.Errorf("unexpected update response: %s, length %d", resp.Status, resp.ContentLength)
	}
	return resp.Body, nil
}

func parse(data []byte, channel, system, arch string) (*Release, source, error) {
	var m struct {
		SchemaVersion, VersionCode              int
		Channel, VersionName, Notes, ReleaseURL string
		Archives                                map[string]archive
	}
	if len(data) > maxManifest || json.Unmarshal(data, &m) != nil || m.SchemaVersion != 1 ||
		m.Channel != channel || m.VersionCode <= 0 || m.VersionCode > 65535 {
		return nil, source{}, errors.New("invalid desktop manifest")
	}
	tag := "v" + m.VersionName
	if channel == Nightly && nightlyName.MatchString(m.VersionName) {
		tag = "pre-release"
	} else if channel != Stable || !stableName.MatchString(m.VersionName) {
		return nil, source{}, errors.New("invalid desktop version")
	}
	if m.ReleaseURL != releases+"/tag/"+tag {
		return nil, source{}, errors.New("invalid desktop release URL")
	}
	base, _, _ := strings.Cut(m.VersionName, "-")
	s := source{archive: m.Archives[system+"-"+arch], Version: fmt.Sprintf("%s.%d", base, m.VersionCode)}
	if len(m.Archives) != 0 {
		if system == "darwin" {
			system = "macos"
		}
		prefix := releases + "/download/" + tag + "/YumeBox-" + system + "-" + arch + "-"
		stamp := tag
		if channel == Nightly {
			stamp = fmt.Sprintf(`[0-9]{6}\.%d`, m.VersionCode)
		} else {
			stamp = regexp.QuoteMeta(stamp)
		}
		if !regexp.MustCompile(`^`+regexp.QuoteMeta(prefix)+stamp+`\.tar\.gz$`).MatchString(s.URL) ||
			s.Size <= 0 || s.Size > 1<<30 || s.Signature == "" {
			return nil, source{}, errors.New("invalid desktop archive")
		}
	}
	return &Release{VersionName: m.VersionName, VersionCode: m.VersionCode, Notes: strings.TrimSpace(m.Notes)}, s, nil
}

func (b Build) Check(ctx context.Context, channel string) (*Release, error) {
	if channel != Stable && channel != Nightly {
		return nil, errors.New("unknown update channel")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	body, err := get(ctx, gateway+channel, 0)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, maxManifest+1))
	if err != nil {
		return nil, err
	}
	r, src, err := parse(data, channel, runtime.GOOS, runtime.GOARCH)
	if err != nil || r.VersionCode <= b.VersionCode {
		return nil, err
	}
	if src.URL != "" && mygo.Updater.Enabled() {
		sourceMu.Lock()
		defer sourceMu.Unlock()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		mygo.Updater.SetSource(src)
		defer mygo.Updater.SetSource(nil)
		r.Update, err = mygo.Updater.Check(ctx)
		if err != nil || r.Update == nil {
			return nil, err // Includes a version MyGo automatically rolled back.
		}
	}
	return r, nil
}
