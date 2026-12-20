// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"
)

type providerJob struct {
	dest string
	req  *http.Request
}

// A provider is optional during import. Prefill only missing caches. Live
// updates and refresh intervals remain under the control of the running core.
func (c *Compiler) Prefetch(ctx context.Context, p profile.Profile, disabled bool, progress func(int, int)) (model.ProviderReport, error) {
	var report model.ProviderReport
	// The kernel handles encrypted sources directly, including provider credentials.
	if p.Encrypted() || len(p.Overrides) == 0 && !strings.Contains(string(p.Content), "-providers") {
		return report, nil
	}
	home, err := c.prepareHome(p.ID)
	if err != nil {
		return report, err
	}
	runtimeOverride, err := buildRuntimeOverride(model.Settings{}, "", "", true)
	if err != nil {
		return report, err
	}
	cfg, _, err := c.Compiler.Compile(ctx, p, "", home, "vpn", disabled, runtimeOverride)
	if err != nil {
		return report, err
	}
	jobs := []providerJob{}
	for _, field := range []string{"proxy-providers", "rule-providers"} {
		entries, _ := cfg[field].(map[string]any)
		for _, raw := range entries {
			item, ok := raw.(map[string]any)
			if !ok || item["type"] != "http" {
				continue
			}
			if via, _ := item["proxy"].(string); via != "" && via != "DIRECT" {
				continue
			}
			path, _ := item["path"].(string)
			dest, _, err := providerDest(home, path)
			if err != nil {
				continue
			}
			if st, err := os.Lstat(dest); err == nil && st.Mode().IsRegular() && st.Size() > 0 {
				report.Cached++
				continue
			}
			source, _ := item["url"].(string)
			u, err := url.Parse(source)
			if err != nil || u.User != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
				continue
			}
			if len(jobs) >= 128 {
				continue
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
			if err != nil {
				continue
			}
			if p.UserAgent != "" {
				req.Header.Set("User-Agent", p.UserAgent)
			}
			headers, _ := item["header"].(map[string]any)
			for key, val := range headers {
				switch values := val.(type) {
				case string:
					req.Header.Set(key, values)
				case []any:
					req.Header.Del(key)
					for _, value := range values {
						if str, ok := value.(string); ok {
							req.Header.Add(key, str)
						}
					}
				}
			}
			jobs = append(jobs, providerJob{dest, req})
		}
	}
	client := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 6 || req.URL.Scheme != via[0].URL.Scheme || !strings.EqualFold(req.URL.Host, via[0].URL.Host) {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	budget := int64(128 << 20)
	deadline, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	for i, job := range jobs {
		if ctx.Err() != nil {
			return report, ctx.Err()
		}
		if progress != nil {
			progress(i+1, len(jobs))
		}
		report.Attempted++
		if deadline.Err() != nil || budget <= 0 {
			report.Failed++
			continue
		}
		n, err := job.download(deadline, client, min(budget, int64(profile.MaxSize)))
		budget -= n
		if err != nil {
			report.Failed++
		}
	}
	return report, ctx.Err()
}

func (j providerJob) download(ctx context.Context, client *http.Client, limit int64) (int64, error) {
	resp, err := client.Do(j.req.WithContext(ctx))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength > limit || strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		return 0, errors.New("Provider 响应无效")
	}
	temp, err := os.CreateTemp(filepath.Dir(j.dest), ".prefetch-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(temp.Name())
	n, err := io.Copy(temp, io.LimitReader(resp.Body, limit+1))
	closeErr := temp.Close()
	if err != nil || closeErr != nil {
		return n, errors.Join(err, closeErr)
	}
	if n == 0 || n > limit {
		return n, errors.New("Provider 文件大小无效")
	}
	if err = ctx.Err(); err != nil {
		return n, err
	}
	// A core may have populated the path during download. Never replace its data.
	if err = os.Link(temp.Name(), j.dest); errors.Is(err, os.ErrExist) {
		return n, nil
	}
	return n, err
}
