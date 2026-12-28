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

package connectivity

import (
	"context"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	CheckTimeout = 3 * time.Second
	SampleCount  = 8
)

var Services = [...]struct {
	Name, URL string
	Domestic  bool
}{
	{"ByteDance", "https://www.bytedance.com/", true},
	{"Bilibili", "https://www.bilibili.com/favicon.ico", true},
	{"GitHub", "https://github.com/", false},
	{"Google", "https://www.google.com/generate_204", false},
}

// Port zero means direct access. Never fall back to it after a proxy failure.
func localClient(port int) *http.Client {
	transport := &http.Transport{}
	if port > 0 {
		endpoint := &url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(port)}
		transport.Proxy = http.ProxyURL(endpoint)
	}
	return &http.Client{
		Transport:     transport,
		Timeout:       CheckTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func CheckService(ctx context.Context, port int, target string, report func(int)) {
	client := localClient(port)
	defer client.CloseIdleConnections()
	sampleDelays(ctx, 2, func() int {
		req, err := http.NewRequestWithContext(ctx, http.MethodHead, target, nil)
		if err != nil {
			return 0
		}
		req.Header.Set("Cache-Control", "no-store")
		start := time.Now()
		res, err := client.Do(req)
		if err != nil {
			return 0
		}
		defer res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode >= 400 {
			return 0
		}
		return max(1, int(time.Since(start).Milliseconds()))
	}, report)
}

func sampleDelays(ctx context.Context, warmups int, probe func() int, report func(int)) {
	for n := 0; n < SampleCount && ctx.Err() == nil; {
		if n > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(55+rand.IntN(71)) * time.Millisecond):
			}
		}
		ms := probe()
		if ctx.Err() != nil {
			return
		}
		// A failed warm-up counts as the first sample so a timeout is visible immediately.
		if warmups > 0 && ms > 0 {
			warmups--
			continue
		}
		warmups = 0
		report(ms)
		n++
	}
}

func Exit(ctx context.Context, port int) (address, operator string) {
	client := localClient(port)
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.ip.sb/geoip", nil)
	if err != nil {
		return "", ""
	}
	// ip.sb sits behind a shared cache; a unique query keeps the observed exit current.
	req.URL.RawQuery = "_=" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if runtime.GOOS == "js" {
		// A Cache-Control header would require a cross-origin preflight.
		req.Header.Set("js.fetch:redirect", "error")
		req.Header.Set("js.fetch:credentials", "omit")
	}
	res, err := client.Do(req)
	if err != nil {
		return "", ""
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", ""
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 4096))
	if err != nil || len(body) == 4096 {
		return "", ""
	}
	return parseExit(body)
}

func parseExit(body []byte) (address, operator string) {
	var record struct {
		IP   string `json:"ip"`
		ASN  uint32 `json:"asn"`
		Name string `json:"asn_organization"`
	}
	if json.Unmarshal(body, &record) != nil {
		return "", ""
	}
	ip, err := netip.ParseAddr(strings.TrimSpace(record.IP))
	if err != nil || ip.Zone() != "" {
		return "", ""
	}
	name := strings.TrimSpace(record.Name)
	switch {
	case record.ASN == 0:
		return ip.String(), name
	case name == "":
		return ip.String(), "AS" + strconv.FormatUint(uint64(record.ASN), 10)
	default:
		return ip.String(), "AS" + strconv.FormatUint(uint64(record.ASN), 10) + " · " + name
	}
}
