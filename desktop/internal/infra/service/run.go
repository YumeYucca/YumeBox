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

package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func runService() error {
	if !supportedPlatform() {
		return errors.New("当前平台不支持内核服务")
	}
	if !filepath.IsAbs(serviceRoot()) {
		return errors.New("无法确定内核服务目录")
	}
	d, err := newDaemon()
	if err != nil {
		return err
	}
	defer d.shutdown()
	return runPlatformService(d)
}

func serveForeground(d *daemon) error {
	ctx, stop := signalContext()
	defer stop()
	return serveIPC(ctx, func(conn io.ReadWriteCloser) {
		serveConn(d, conn)
	})
}

func parseElevateArgs(args []string) (action, root string, err error) {
	if len(args) != 3 || args[1] != "--data-root" || args[0] == "" || args[2] == "" {
		return "", "", errors.New("提权参数无效")
	}
	return args[0], args[2], nil
}

func handleElevate(args []string) int {
	action, root, err := parseElevateArgs(args)
	if err == nil {
		err = elevateAction(action, root)
	}
	return reportElevate(root, err)
}

func elevateAction(action, dataRoot string) error {
	if !filepath.IsAbs(serviceRoot()) || !filepath.IsAbs(dataRoot) {
		return errors.New("无效的内核服务目录")
	}
	switch action {
	case "install", "restart":
		token, err := readToken(dataRoot)
		if err != nil {
			return errors.New("缺少服务令牌，请从应用主程序重试")
		}
		if err := os.MkdirAll(serviceRoot(), 0o700); err != nil {
			return err
		}
		if err := secureServiceRoot(serviceRoot()); err != nil {
			return err
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if resolved, resolveErr := filepath.EvalSymlinks(exe); resolveErr == nil {
			exe = resolved
		}
		stamp, err := bundleStamp(exe, dataRoot)
		if err != nil {
			return err
		}
		cfg := installConfig{Token: token, UserRoot: dataRoot, Bundle: stamp}
		if uid, ok := userRootUID(dataRoot); ok {
			cfg.UserUID = &uid
		}
		return installOSService(exe, cfg)
	case "uninstall":
		if err := uninstallOSService(); err != nil {
			return err
		}
		if runtime.GOOS == "darwin" {
			// Only the service writes here; profiles stay in the user's data root.
			return os.RemoveAll(serviceRoot())
		}
		err := removeInstallConfig()
		// Older service installs also staged a Meta executable; clean optional kernels too.
		removeNames := append(serviceBinaries(), kernel.BinaryName("meta"))
		for _, id := range model.KnownKernels() {
			if id != model.KernelAlpha {
				removeNames = append(removeNames, kernel.BinaryName(id))
			}
		}
		for _, name := range removeNames {
			if e := os.Remove(filepath.Join(serviceRoot(), name)); e != nil && !errors.Is(e, os.ErrNotExist) {
				err = errors.Join(err, e)
			}
		}
		return err
	default:
		return errors.New("未知的提权操作")
	}
}

func waitService(ctx context.Context, userRoot string, timeout time.Duration) error {
	client := NewClient(userRoot)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		attempt, done := context.WithTimeout(ctx, 600*time.Millisecond)
		err := client.Ping(attempt)
		done()
		if err == nil || errors.Is(err, os.ErrPermission) || (!errors.Is(err, ErrUnavailable) && !errors.Is(err, context.DeadlineExceeded)) {
			return err
		}
		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func serviceBinaries() []string {
	name := "yumebox-service"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return []string{name, kernel.BinaryName(model.KernelAlpha)}
}

func bundleFiles(exe string) []string {
	assets := filepath.Dir(exe)
	if runtime.GOOS == "darwin" && filepath.Base(assets) == "MacOS" {
		assets = filepath.Join(filepath.Dir(assets), "Resources")
	}
	files := serviceBinaries()
	files[0] = exe
	for i := 1; i < len(files); i++ {
		files[i] = filepath.Join(assets, files[i])
	}
	return files
}

// This is a freshness check for updates, independent of IPC authentication.
// Including optional user-installed kernels ensures switching to a newly
// downloaded kernel in TUN mode automatically prompts to sync serviceRoot.
func bundleStamp(exe, dataRoot string) (string, error) {
	stamp := ""
	for _, src := range bundleFiles(exe) {
		info, err := os.Lstat(src)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return "", fmt.Errorf("无效的程序文件 · %s", filepath.Base(src))
		}
		stamp += fmt.Sprintf("%d-%d/", info.Size(), info.ModTime().UnixNano())
	}
	assets := filepath.Dir(exe)
	if runtime.GOOS == "darwin" && filepath.Base(assets) == "MacOS" {
		assets = filepath.Join(filepath.Dir(assets), "Resources")
	}
	for _, id := range model.KnownKernels() {
		if id == model.KernelAlpha {
			continue
		}
		src, err := (kernel.Manager{}).Executable(dataRoot, assets, id)
		if err != nil {
			stamp += id + ":none/"
			continue
		}
		info, err := os.Lstat(src)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			stamp += id + ":none/"
			continue
		}
		stamp += fmt.Sprintf("%s:%d-%d/", id, info.Size(), info.ModTime().UnixNano())
	}
	return stamp, nil
}

// A service must keep working after a portable app is moved or its mount
// disappears. Only the elevated installer can replace these files.
func stageBinaries(exe string, cfg installConfig) (string, error) {
	names := serviceBinaries()
	for i, src := range bundleFiles(exe) {
		name := names[i]
		data, err := os.ReadFile(src)
		if err != nil {
			return "", err
		}
		if err := writeFileAtomic(filepath.Join(serviceRoot(), name), data, 0o700); err != nil {
			return "", fmt.Errorf("安装 %s 失败 · %w", name, err)
		}
	}
	// Stage optional user-imported or bundled kernels into root-owned serviceRoot
	// only during explicit admin elevation; remove any that are no longer present.
	assets := filepath.Dir(exe)
	if runtime.GOOS == "darwin" && filepath.Base(assets) == "MacOS" {
		assets = filepath.Join(filepath.Dir(assets), "Resources")
	}
	for _, id := range model.KnownKernels() {
		if id == model.KernelAlpha {
			continue
		}
		dst := filepath.Join(serviceRoot(), kernel.BinaryName(id))
		src, err := (kernel.Manager{}).Executable(cfg.UserRoot, assets, id)
		if err != nil {
			_ = os.Remove(dst)
			continue
		}
		info, lstatErr := os.Lstat(src)
		if lstatErr != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 256<<20 {
			_ = os.Remove(dst)
			continue
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return "", err
		}
		if err := writeFileAtomic(dst, data, 0o700); err != nil {
			return "", fmt.Errorf("安装 %s 失败 · %w", filepath.Base(dst), err)
		}
	}
	// Ping trusts this stamp. Publish it only after both replacements succeed.
	if err := writeInstallConfig(cfg); err != nil {
		return "", err
	}
	return filepath.Join(serviceRoot(), names[0]), nil
}
