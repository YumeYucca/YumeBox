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

package kernel

import (
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

const (
	maxKernelArchiveBytes = 128 << 20
	maxKernelBinaryBytes  = 256 << 20
)

type remoteChannel struct {
	repo        string
	tag         string // empty means resolve via releases/latest redirect
	versionFile string // non-empty means read version string from this release asset
	hasChecksum bool
}

var remoteChannels = map[string]remoteChannel{
	model.KernelAlphaLatest: {
		repo:        "MetaCubeX/mihomo",
		tag:         "Prerelease-Alpha",
		versionFile: "version.txt",
		hasChecksum: true,
	},
	model.KernelRelease: {
		repo: "MetaCubeX/mihomo",
	},
	model.KernelSmart: {
		repo:        "vernesong/mihomo",
		tag:         "Prerelease-Alpha",
		versionFile: "version.txt",
		hasChecksum: true,
	},
}

func isOnlineKernel(id string) bool {
	_, ok := remoteChannels[id]
	return ok
}

func remoteHTTPClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.ResponseHeaderTimeout = 30 * time.Second
	return &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("重定向次数过多")
			}
			if !strings.EqualFold(req.URL.Scheme, "https") {
				return errors.New("拒绝降级到非 HTTPS 下载地址")
			}
			return nil
		},
	}
}

func mihomoAssetName(goos, goarch, version string) (string, error) {
	switch goos {
	case "linux", "darwin":
		if goarch != "amd64" && goarch != "arm64" {
			return "", fmt.Errorf("暂不支持当前架构：%s/%s", goos, goarch)
		}
		return fmt.Sprintf("mihomo-%s-%s-%s.gz", goos, goarch, version), nil
	case "windows":
		if goarch != "amd64" && goarch != "arm64" {
			return "", fmt.Errorf("暂不支持当前架构：%s/%s", goos, goarch)
		}
		return fmt.Sprintf("mihomo-windows-%s-%s.zip", goarch, version), nil
	default:
		return "", fmt.Errorf("暂不支持当前平台：%s/%s", goos, goarch)
	}
}

func (Manager) Download(ctx context.Context, root, id string, progress func(model.KernelProgress)) (string, error) {
	ch, ok := remoteChannels[id]
	if !ok {
		return "", errors.New("所选内核不支持在线下载")
	}
	if root == "" {
		return "", errors.New("无效的数据目录")
	}
	report := func(stage string, done, total int64) {
		if progress != nil {
			progress(model.KernelProgress{Stage: stage, Done: done, Total: total})
		}
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
	}
	client := remoteHTTPClient()
	report("获取版本信息", 0, 0)
	tag, version, err := resolveChannelRelease(ctx, client, ch)
	if err != nil {
		return "", err
	}
	asset, err := mihomoAssetName(runtime.GOOS, runtime.GOARCH, version)
	if err != nil {
		return "", err
	}
	baseURL := fmt.Sprintf("https://github.com/%s/releases/download/%s", ch.repo, tag)
	var expectedSHA string
	if ch.hasChecksum {
		checksums, err := fetchSmallText(ctx, client, baseURL+"/checksums.txt")
		if err != nil {
			return "", fmt.Errorf("获取内核校验文件失败：%w", err)
		}
		expectedSHA = parseChecksum(checksums, asset)
		if expectedSHA == "" {
			return "", fmt.Errorf("校验文件中未找到 %s", asset)
		}
	}

	dir := UserDir(root)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	archiveFile, err := os.CreateTemp(dir, ".kernel-dl-*")
	if err != nil {
		return "", err
	}
	archivePath := archiveFile.Name()
	defer os.Remove(archivePath)

	gotSHA, totalBytes, err := downloadToFile(ctx, client, baseURL+"/"+asset, archiveFile, maxKernelArchiveBytes, report)
	closeErr := archiveFile.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	report("校验并解压内核", totalBytes, totalBytes)
	if expectedSHA != "" && !strings.EqualFold(gotSHA, expectedSHA) {
		return "", errors.New("内核压缩包 SHA-256 校验失败")
	}

	dest := filepath.Join(dir, BinaryName(id))
	if err := extractKernelArchive(archivePath, asset, dest); err != nil {
		return "", err
	}
	clearVersionCache(dest)
	return version, nil
}

func resolveChannelRelease(ctx context.Context, client *http.Client, ch remoteChannel) (tag, version string, err error) {
	if ch.tag != "" {
		tag = ch.tag
		raw, err := fetchSmallText(ctx, client, fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", ch.repo, tag, ch.versionFile))
		if err != nil {
			return "", "", fmt.Errorf("获取内核版本失败：%w", err)
		}
		version = strings.TrimSpace(raw)
		if version == "" || strings.ContainsAny(version, "/\\ \t\r\n") {
			return "", "", errors.New("无效的远程内核版本")
		}
		return tag, version, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://github.com/%s/releases/latest", ch.repo), nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "YumeBox")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("获取最新版本失败：%w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("获取最新版本失败（HTTP %d）", resp.StatusCode)
	}
	tag = path.Base(strings.TrimRight(resp.Request.URL.Path, "/"))
	if tag == "" || tag == "releases" || tag == "latest" {
		return "", "", errors.New("无法解析最新内核版本号")
	}
	return tag, tag, nil
}

func fetchSmallText(ctx context.Context, client *http.Client, rawURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "YumeBox")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

type progressWriter struct {
	total  int64
	done   int64
	last   time.Time
	report func(stage string, done, total int64)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	now := time.Now()
	if now.Sub(p.last) >= 100*time.Millisecond {
		p.last = now
		p.report("下载中", p.done, p.total)
	}
	return len(b), nil
}

func downloadToFile(ctx context.Context, client *http.Client, rawURL string, dst *os.File, limit int64, report func(string, int64, int64)) (string, int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("User-Agent", "YumeBox")
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("下载内核失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", 0, fmt.Errorf("下载内核失败（HTTP %d）", resp.StatusCode)
	}
	total := max(int64(0), resp.ContentLength)
	report("下载中", 0, total)
	hasher := sha256.New()
	pw := &progressWriter{total: total, last: time.Now(), report: report}
	n, err := io.Copy(io.MultiWriter(dst, hasher, pw), io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return "", 0, fmt.Errorf("写入内核安装包失败：%w", err)
	}
	if n == 0 {
		return "", 0, errors.New("下载的内核文件为空")
	}
	if n > limit {
		return "", 0, errors.New("下载的内核文件超出大小限制")
	}
	if total == 0 {
		total = n
	}
	report("下载中", n, total)
	return hex.EncodeToString(hasher.Sum(nil)), total, nil
}

func parseChecksum(content, asset string) string {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "./")
		if name == asset || path.Base(name) == asset {
			return fields[0]
		}
	}
	return ""
}

func extractKernelArchive(archivePath, assetName, dest string) error {
	dir := filepath.Dir(dest)
	tmp, err := os.CreateTemp(dir, ".kernel-bin-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	var extractErr error
	switch {
	case strings.HasSuffix(assetName, ".gz"):
		extractErr = extractGzip(archivePath, tmp)
	case strings.HasSuffix(assetName, ".zip"):
		extractErr = extractZipBinary(archivePath, tmp)
	default:
		extractErr = errors.New("不支持的内核压缩格式")
	}
	if extractErr == nil {
		extractErr = checkMihomo(tmp)
	}
	closeErr := tmp.Close()
	if extractErr != nil {
		return extractErr
	}
	if closeErr != nil {
		return closeErr
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(tmpPath, 0o755); err != nil {
			return err
		}
	}
	return os.Rename(tmpPath, dest)
}

func extractGzip(archivePath string, dst io.Writer) error {
	src, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer src.Close()
	gz, err := gzip.NewReader(src)
	if err != nil {
		return fmt.Errorf("解压内核失败：%w", err)
	}
	defer gz.Close()
	n, err := io.Copy(dst, io.LimitReader(gz, maxKernelBinaryBytes+1))
	if err != nil {
		return fmt.Errorf("解压内核失败：%w", err)
	}
	if n == 0 || n > maxKernelBinaryBytes {
		return errors.New("解压后的内核文件大小异常")
	}
	return nil
}

func extractZipBinary(archivePath string, dst io.Writer) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("打开内核压缩包失败：%w", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(f.Name), ".exe") {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			n, copyErr := io.Copy(dst, io.LimitReader(rc, maxKernelBinaryBytes+1))
			closeErr := rc.Close()
			if copyErr != nil {
				return fmt.Errorf("解压内核失败：%w", copyErr)
			}
			if closeErr != nil {
				return closeErr
			}
			if n == 0 || n > maxKernelBinaryBytes {
				return errors.New("解压后的内核文件大小异常")
			}
			return nil
		}
	}
	return errors.New("压缩包中未找到内核可执行文件")
}
