// SPDX-License-Identifier: AGPL-3.0-only
package substore

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const Backend = "2.44.53"
const Frontend = "2.34.6"

type resource struct {
	repo, version, filename, digest string
}

var releases = []resource{
	{"Sub-Store", Backend, "sub-store.bundle.js", "641bb5bc0db2eeedf636e09a8dac0bd28dfdd0be3b5257c163b62836ee45e5cb"},
	{"Sub-Store-Front-End", Frontend, "dist.zip", "76d19dc3fcef5ee6faeefba43e44c9a983fdabad85ff792d0372da6c4d648c5f"},
}

func (r resource) name() string { return r.version + "-" + r.filename }
func (r resource) read(src io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(src, 16<<20))
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != r.digest {
		return nil, fmt.Errorf("%s 校验失败", r.filename)
	}
	return data, nil
}
func (r resource) download(ctx context.Context, dir string) error {
	endpoint := fmt.Sprintf("https://github.com/sub-store-org/%s/releases/download/%s/%s", r.repo, r.version, r.filename)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("Sub-Store 下载失败，请检查网络")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("Sub-Store HTTP %d", resp.StatusCode)
	}
	return r.install(dir, resp.Body)
}
func (r resource) install(dir string, src io.Reader) error {
	data, err := r.read(src)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if closeErr := file.Close(); err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return os.Rename(file.Name(), filepath.Join(dir, r.name()))
}
func (s *Service) Install(ctx context.Context) error {
	if err := os.MkdirAll(s.Root, 0700); err != nil {
		return err
	}
	for _, r := range releases {
		if err := r.download(ctx, s.Root); err != nil {
			return err
		}
	}
	return nil
}

// Only materialize the two pinned releases. User data is kept outside this
// short-lived directory and can never replace the entry point through restore.
func (s *Service) stage(dir string) error {
	for _, r := range releases {
		file, err := os.Open(filepath.Join(s.Root, r.name()))
		if err != nil {
			return errors.New("请先下载 Sub-Store 前后端资源")
		}
		data, err := r.read(file)
		file.Close()
		if err != nil {
			return err
		}
		if r.filename == "dist.zip" {
			return unpack(data, dir)
		}
		if err = os.WriteFile(filepath.Join(dir, r.filename), data, 0600); err != nil {
			return err
		}
	}
	return errors.New("缺少 Sub-Store 前端")
}
func unpack(data []byte, dir string) error {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	budget := uint64(64 << 20)
	for _, entry := range archive.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		if !strings.HasPrefix(entry.Name, "dist/") || !fs.ValidPath(entry.Name) || !entry.Mode().IsRegular() || strings.ContainsAny(entry.Name, "\\:") || entry.UncompressedSize64 > budget {
			return errors.New("Sub-Store 归档无效")
		}
		budget -= entry.UncompressedSize64
		path := filepath.Join(dir, filepath.FromSlash(entry.Name))
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		src, err := entry.Open()
		if err != nil {
			return err
		}
		blob, err := io.ReadAll(io.LimitReader(src, int64(entry.UncompressedSize64)+1))
		src.Close()
		if err != nil {
			return err
		}
		if err = os.WriteFile(path, blob, 0600); err != nil {
			return err
		}
	}
	_, err = os.Stat(filepath.Join(dir, "dist", "index.html"))
	return err
}
