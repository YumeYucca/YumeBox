// SPDX-License-Identifier: AGPL-3.0-only

package connectivity

import (
	"context"
	"io"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"net/url"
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

// Always use the running kernel's mixed port, never the system proxy or a direct fallback.
func localClient(port int) *http.Client {
	endpoint := &url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(port)}
	return &http.Client{
		Transport:     &http.Transport{Proxy: http.ProxyURL(endpoint)},
		Timeout:       CheckTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func CheckService(ctx context.Context, port int, target string, remote func(context.Context, string) int, report func(int)) {
	if port == 0 {
		sampleDelays(ctx, 0, func() int {
			attempt, cancel := context.WithTimeout(ctx, CheckTimeout)
			defer cancel()
			return remote(attempt, target)
		}, report)
		return
	}
	client := localClient(port)
	defer client.CloseIdleConnections()
	sampleDelays(ctx, 2, func() int {
		req, _ := http.NewRequestWithContext(ctx, http.MethodHead, target, nil)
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

func ExitAddress(ctx context.Context, port int) string {
	client := localClient(port)
	defer client.CloseIdleConnections()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api64.ipify.org", nil)
	res, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 64))
	if err != nil || len(body) == 64 {
		return ""
	}
	ip, err := netip.ParseAddr(strings.TrimSpace(string(body)))
	if err != nil || ip.Zone() != "" {
		return ""
	}
	return ip.String()
}
