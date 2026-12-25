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

// Package geo manages the shared Mihomo databases in the application data directory.
package geo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/runtimefiles"
)

var Names = []string{"geoip.metadb", "geosite.dat", "GeoLite2-ASN.mmdb"}

const release = "https://api.github.com/repos/MetaCubeX/meta-rules-dat/releases/tags/latest"
const maxBytes = 128 << 20

type Manager struct{ Root, Assets string }
type Asset struct {
	Name   string
	Digest string
	Size   int64
	URL    string `json:"browser_download_url"`
}

// RuntimeName maps the upstream release asset to the basename Mihomo resolves.
func RuntimeName(name string) string {
	if name == "GeoLite2-ASN.mmdb" {
		return "ASN.mmdb"
	}
	return name
}

func (m Manager) local(name string) string { return filepath.Join(m.Root, RuntimeName(name)) }

func (m Manager) Source(name string) (string, bool) {
	if !slices.Contains(Names, name) {
		return "", false
	}
	dest := m.local(name)
	bundled := filepath.Join(m.Assets, "geo", name)
	if st, err := os.Lstat(dest); err == nil && st.Mode().IsRegular() {
		original, err := os.Stat(bundled)
		return dest, err != nil || original.Size() != st.Size() || !original.ModTime().Equal(st.ModTime())
	}
	return bundled, false
}

func fetch(ctx context.Context, location string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "YumeBox")
	client := http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 6 {
			return errors.New("资源重定向无效")
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("获取 Geo 数据失败，请检查网络")
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("获取 Geo 数据失败 · HTTP %d", resp.StatusCode)
	}
	return resp.Body, nil
}
func (m Manager) Update(ctx context.Context, name string) error {
	if !slices.Contains(Names, name) {
		return errors.New("未知 Geo 数据")
	}
	body, err := fetch(ctx, release)
	if err != nil {
		return err
	}
	var meta struct{ Assets []Asset }
	err = json.NewDecoder(io.LimitReader(body, 4<<20)).Decode(&meta)
	body.Close()
	if err != nil {
		return errors.New("无法解析 Geo 版本信息")
	}
	for _, asset := range meta.Assets {
		if asset.Name != name {
			continue
		}
		u, err := url.Parse(asset.URL)
		if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.Path != "/MetaCubeX/meta-rules-dat/releases/download/latest/"+name || u.User != nil {
			return errors.New("Geo 资源地址不匹配")
		}
		data, err := fetch(ctx, asset.URL)
		if err != nil {
			return err
		}
		defer data.Close()
		return m.install(ctx, asset, data)
	}
	return errors.New("发布版本中缺少所选 Geo 数据")
}
func (m Manager) install(ctx context.Context, asset Asset, src io.Reader) error {
	digest, ok := strings.CutPrefix(asset.Digest, "sha256:")
	if !slices.Contains(Names, asset.Name) || !ok || len(digest) != 64 || asset.Size <= 0 || asset.Size > maxBytes {
		return errors.New("资源缺少有效的大小或 SHA-256")
	}
	dest := m.local(asset.Name)
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	sum := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, sum), io.LimitReader(src, asset.Size+1))
	if err != nil {
		return err
	}
	if written != asset.Size || hex.EncodeToString(sum.Sum(nil)) != digest {
		return errors.New("Geo 大小或 SHA-256 校验失败，已保留旧版本")
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}

func (m Manager) manifestPath() string { return filepath.Join(m.Root, ".geo-bundled.json") }

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (m Manager) loadBundledManifest() map[string]string {
	raw, err := os.ReadFile(m.manifestPath())
	if err != nil {
		return map[string]string{}
	}
	var out map[string]string
	if json.Unmarshal(raw, &out) != nil || out == nil {
		return map[string]string{}
	}
	return out
}

func (m Manager) saveBundledManifest(sums map[string]string) {
	data, err := json.Marshal(sums)
	if err != nil {
		return
	}
	_ = os.WriteFile(m.manifestPath(), data, 0o600)
}

// Stage seeds one shared home. A downloaded database takes precedence over
// the package, including updates from the former geo/ directory.
func (m Manager) Stage() error {
	recorded := m.loadBundledManifest()
	manifestDirty := false
	for _, name := range Names {
		dest := m.local(name)
		bundledPath := filepath.Join(m.Assets, "geo", name)
		bundledSum, hasBundled := "", false
		if sum, err := fileSHA256(bundledPath); err == nil {
			bundledSum, hasBundled = sum, true
		}
		if st, err := os.Lstat(dest); err == nil {
			if !st.Mode().IsRegular() || st.Size() == 0 {
				return fmt.Errorf("无效的 Geo 数据 %s", dest)
			}
			// Only upgrade an unmodified bundled copy when a newer release ships
			// a different bundled digest; never downgrade user-downloaded updates.
			if hasBundled && recorded[name] != bundledSum {
				if recorded[name] != "" {
					if destSum, dErr := fileSHA256(dest); dErr == nil && destSum == recorded[name] {
						src, openErr := os.Open(bundledPath)
						if openErr != nil {
							return openErr
						}
						bInfo, statErr := src.Stat()
						var copyErr error
						if statErr == nil {
							copyErr = runtimefiles.Copy(src, bInfo, dest)
						}
						src.Close()
						if statErr != nil {
							return statErr
						}
						if copyErr != nil {
							return copyErr
						}
						recorded[name] = bundledSum
						manifestDirty = true
					}
				} else if destSum, dErr := fileSHA256(dest); dErr == nil && destSum == bundledSum {
					recorded[name] = bundledSum
					manifestDirty = true
				}
			}
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		legacy := filepath.Join(m.Root, "geo", name)
		if st, err := os.Lstat(legacy); err == nil && st.Mode().IsRegular() && st.Size() > 0 {
			if err := os.Rename(legacy, dest); err != nil {
				return err
			}
			if hasBundled {
				if destSum, dErr := fileSHA256(dest); dErr == nil && destSum == bundledSum {
					recorded[name] = bundledSum
					manifestDirty = true
				}
			}
			continue
		}
		src, err := os.Open(bundledPath)
		if err != nil {
			return fmt.Errorf("缺少 Geo 数据 %s: %w", name, err)
		}
		st, err := src.Stat()
		if err == nil {
			err = runtimefiles.Copy(src, st, dest)
		}
		src.Close()
		if err != nil {
			return err
		}
		if hasBundled {
			recorded[name] = bundledSum
			manifestDirty = true
		}
	}
	if manifestDirty {
		m.saveBundledManifest(recorded)
	}
	_ = os.Remove(filepath.Join(m.Root, "geo")) // Only if migration emptied it.
	return nil
}
