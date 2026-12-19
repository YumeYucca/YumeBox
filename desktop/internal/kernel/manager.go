// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

//go:embed index.json
var index []byte

//go:embed index.pub
var publicKey string

//go:embed index.sig
var signature string

const Bundled = "Mihomo Alpha · 148bb6b3"
const maxArchive = 64 << 20
const maxBinary = 160 << 20

type Driver string

const (
	Mihomo  Driver = "mihomo"
	ClashRS Driver = "clash-rs"
	MeowRS  Driver = "meow-rs"
)

type Build struct {
	ID, Name, URL, Archive, Binary string
	Runtime                        Driver
	Format, Entry                  string
}

var safeID = regexp.MustCompile("^[a-z0-9][a-z0-9.-]{0,79}$")

func (b Build) valid() bool {
	if !safeID.MatchString(b.ID) || b.Name == "" {
		return false
	}
	u, err := url.Parse(b.URL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return false
	}
	for _, digest := range []string{b.Archive, b.Binary} {
		if raw, err := hex.DecodeString(digest); err != nil || len(raw) != sha256.Size {
			return false
		}
	}
	switch b.Runtime {
	case Mihomo:
		return b.Format == "gzip" && b.Entry == ""
	case ClashRS:
		return b.Format == "raw" && b.Entry == "" && b.Archive == b.Binary
	case MeowRS:
		return b.Format == "tar.gz" && filepath.IsLocal(b.Entry) && filepath.Clean(b.Entry) == b.Entry && filepath.Base(b.Entry) == "meow"
	}
	return false
}

func (b Build) Filename() string {
	switch b.Format {
	case "raw":
		return b.ID
	case "tar.gz":
		return b.ID + ".tar.gz"
	default:
		return b.ID + ".gz"
	}
}

func DriverFor(id string) Driver {
	if id == "" {
		return Mihomo
	}
	builds, _ := Catalog()
	for _, b := range builds {
		if b.ID == id {
			return b.Runtime
		}
	}
	return ""
}

func Catalog() ([]Build, error) {
	if active := online.Load(); active != nil {
		return append([]Build(nil), active.builds...), nil
	}
	return verify(index, signature)
}
func verify(raw []byte, sig string) ([]Build, error) { return verifyWithKey(raw, sig, publicKey) }
func verifyWithKey(raw []byte, sig, key string) ([]Build, error) {
	pub, err := hex.DecodeString(strings.TrimSpace(key))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("无效的内核索引公钥")
	}
	proof, err := hex.DecodeString(strings.TrimSpace(sig))
	if err != nil || !ed25519.Verify(pub, raw, proof) {
		return nil, errors.New("内核索引签名校验失败")
	}
	var manifest struct {
		ABI      int
		Platform string
		Builds   []Build
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, err
	}
	if manifest.ABI != 1 || manifest.Platform != runtime.GOOS+"/"+runtime.GOARCH {
		return nil, errors.New("当前平台仅提供随包内核")
	}
	if len(manifest.Builds) == 0 || len(manifest.Builds) > 128 {
		return nil, errors.New("内核索引条目数量无效")
	}
	seen := make(map[string]bool)
	for _, b := range manifest.Builds {
		if !b.valid() || seen[b.ID] {
			return nil, errors.New("内核索引条目无效或重复")
		}
		seen[b.ID] = true
	}
	return manifest.Builds, nil
}
func Label(id string) string {
	if id == "" {
		return Bundled
	}
	builds, _ := Catalog()
	for _, b := range builds {
		if b.ID == id {
			return b.Name
		}
	}
	return "内核不可用"
}
func (b Build) path(root string) string {
	return filepath.Join(root, "kernels", b.ID, string(b.Runtime))
}
func (b Build) Installed(root string) bool {
	if !b.valid() {
		return false
	}
	info, err := os.Lstat(b.path(root))
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0100 != 0
}
func check(r io.Reader, w io.Writer, digest string, limit int64) error {
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(hash, w), io.LimitReader(r, limit+1))
	if err != nil {
		return err
	}
	if size > limit || hex.EncodeToString(hash.Sum(nil)) != digest {
		return errors.New("内核文件大小或 SHA-256 校验失败")
	}
	return nil
}
func Resolve(root, assets, id string) (string, error) {
	if id == "" {
		name := "mihomo"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		return filepath.Join(assets, name), nil
	}
	builds, err := Catalog()
	if err != nil {
		return "", err
	}
	for _, b := range builds {
		if b.ID != id {
			continue
		}
		if !b.Installed(root) {
			return "", errors.New("请先安装所选内核或恢复随包版本")
		}
		path := b.path(root)
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer f.Close()
		return path, check(f, io.Discard, b.Binary, maxBinary)
	}
	return "", errors.New("不支持所选内核")
}
func (b Build) Download(ctx context.Context, root string) error {
	if !b.valid() {
		return errors.New("内核下载信息无效")
	}
	client := http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 5 {
			return errors.New("内核下载重定向无效")
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.URL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("内核下载 HTTP %d", resp.StatusCode)
	}
	return b.Install(ctx, root, resp.Body)
}
func (b Build) Install(ctx context.Context, root string, src io.Reader) error {
	if !b.valid() {
		return errors.New("内核安装信息无效")
	}
	dest := b.path(root)
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	archive, err := os.CreateTemp(dir, "download-")
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()
	if err = check(src, archive, b.Archive, maxArchive); err != nil {
		return err
	}
	if _, err = archive.Seek(0, 0); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, "kernel-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err = b.extract(archive, f); err != nil {
		return err
	}
	if err = f.Chmod(0700); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return os.Rename(f.Name(), dest)
}

// Never unpack archive paths into the profile or kernel directory.
func (b Build) extract(archive io.Reader, dest io.Writer) error {
	if b.Format == "raw" {
		return check(archive, dest, b.Binary, maxBinary)
	}
	reader, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	if b.Format == "gzip" {
		return check(reader, dest, b.Binary, maxBinary)
	}
	limited := &io.LimitedReader{R: reader, N: maxBinary + 16<<20}
	tr := tar.NewReader(limited)
	found := false
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Name != b.Entry {
			continue
		}
		if found || h.Typeflag != tar.TypeReg || h.Size > maxBinary {
			return errors.New("内核归档中的可执行文件无效")
		}
		if err := check(tr, dest, b.Binary, maxBinary); err != nil {
			return err
		}
		found = true
	}
	if !found || limited.N == 0 {
		return errors.New("缺少内核文件或归档过大")
	}
	return nil
}

func (b Build) Remove(root string) error {
	if !b.valid() {
		return errors.New("内核信息无效")
	}
	return os.Remove(b.path(root))
}
