// SPDX-License-Identifier: AGPL-3.0-only
// Package geo keeps an optional verified local version of each bundled database.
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
)

var Names = []string{"geoip.metadb", "geosite.dat", "GeoLite2-ASN.mmdb", "country.mmdb"}

const release = "https://api.github.com/repos/MetaCubeX/meta-rules-dat/releases/tags/latest"
const maxBytes = 128 << 20

type Manager struct{ Root, Assets string }
type Asset struct {
	Name   string
	Digest string
	Size   int64
	URL    string `json:"browser_download_url"`
}

func (m Manager) local(name string) string { return filepath.Join(m.Root, "geo", name) }
func (m Manager) Source(name string) (string, bool) {
	if !slices.Contains(Names, name) {
		return "", false
	}
	if st, err := os.Lstat(m.local(name)); err == nil && st.Mode().IsRegular() {
		return m.local(name), true
	}
	return filepath.Join(m.Assets, "geo", name), false
}

func (m Manager) CanReset(name string) bool { return m.checkReset(name) == nil }

func (m Manager) checkReset(name string) error {
	if !slices.Contains(Names, name) {
		return errors.New("未知 Geo 数据")
	}
	local, err := os.Lstat(m.local(name))
	if err != nil {
		return err
	}
	bundled, err := os.Open(filepath.Join(m.Assets, "geo", name))
	if err != nil {
		return errors.New("无法读取内置 Geo 数据，已保留本地文件")
	}
	defer bundled.Close()
	st, err := bundled.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 || !local.Mode().IsRegular() || os.SameFile(st, local) {
		return errors.New("无法恢复内置 Geo 数据，已保留本地文件")
	}
	return nil
}

func (m Manager) Reset(name string) error {
	// The bundled file may have disappeared since the page was loaded.
	err := m.checkReset(name)
	if err == nil {
		err = os.Remove(m.local(name))
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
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

// Replace profile copies atomically. A running core can finish using the old
// mapped file. The source path and timestamp distinguish bundled and local data.
func (m Manager) Stage(dir string) error {
	for _, name := range Names {
		src, local := m.Source(name)
		st, err := os.Stat(src)
		if err != nil {
			return fmt.Errorf("缺少 Geo 数据 %s", name)
		}
		dest := filepath.Join(dir, name)
		stamp := fmt.Sprintf("%t-%d-%d", local, st.Size(), st.ModTime().UnixNano())
		marker := filepath.Join(dir, ".geo-"+name+".version")
		content, _ := os.ReadFile(marker)
		if string(content) == stamp {
			if existing, err := os.Stat(dest); err == nil && existing.Size() == st.Size() {
				continue
			}
		}
		if err = copyGeo(src, dest); err != nil {
			return err
		}
		if err = os.WriteFile(marker, []byte(stamp), 0600); err != nil {
			return err
		}
	}
	return nil
}

func copyGeo(src, dest string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	temp, err := os.CreateTemp(filepath.Dir(dest), "geo-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = io.Copy(temp, f)
	closeErr := temp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), dest)
}
