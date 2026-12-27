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

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"go.yaml.in/yaml/v3"
)

type providerJob struct {
	dest string
	req  *http.Request
}

// A provider is optional during import. Prefill only missing caches. Live
// updates and refresh intervals remain under the control of the running core.
func (c *Compiler) Prefetch(ctx context.Context, p profile.Profile, progress func(int, int)) (model.ProviderReport, error) {
	var report model.ProviderReport
	if p.Encrypted() || !strings.Contains(string(p.Content), "-providers") {
		return report, nil
	}
	if !validProfileID(p.ID) {
		return report, errors.New("配置 ID 无效")
	}
	home := ProfileHome(c.Root, p.ID)
	var providers struct {
		Proxies map[string]any `yaml:"proxy-providers"`
		Rules   map[string]any `yaml:"rule-providers"`
	}
	if err := yaml.Unmarshal(p.Content, &providers); err != nil {
		return report, yamlError(err, false)
	}
	jobs := []providerJob{}
	for _, entries := range []map[string]any{providers.Proxies, providers.Rules} {
		for _, raw := range entries {
			item, ok := raw.(map[string]any)
			kind, _ := item["type"].(string)
			if !ok || !strings.EqualFold(kind, "http") {
				continue
			}
			if via, _ := item["proxy"].(string); via != "" && via != "DIRECT" {
				continue
			}
			path := providerPath(item["path"])
			dest, err := providerDest(home, path)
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
			req.Header.Set("User-Agent", profile.UserAgent)
			if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
				return report, err
			}
			jobs = append(jobs, providerJob{dest, req})
		}
	}
	client := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 6 || req.URL.User != nil {
			return http.ErrUseLastResponse
		}
		if req.URL.Scheme != "https" && req.URL.Scheme != "http" {
			return http.ErrUseLastResponse
		}
		for _, prev := range via {
			if prev.URL.Scheme == "https" && req.URL.Scheme != "https" {
				return http.ErrUseLastResponse
			}
		}
		if !strings.EqualFold(req.URL.Host, via[len(via)-1].URL.Host) {
			req.Header.Del("Authorization")
			req.Header.Del("Cookie")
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
	if resp.StatusCode != http.StatusOK || resp.ContentLength > limit || strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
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
	if err = os.Link(temp.Name(), j.dest); err == nil || errors.Is(err, os.ErrExist) {
		return n, nil
	}
	// Filesystems without hard links (e.g. FAT32/exFAT portable drives) fall back
	// to exclusive creation so an existing file is still never overwritten.
	return n, copyExclusive(temp.Name(), j.dest)
}

func copyExclusive(srcPath, destPath string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(destPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(destPath)
		return errors.Join(copyErr, closeErr)
	}
	return nil
}
