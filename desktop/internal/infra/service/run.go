// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
	"runtime"

	"github.com/YumeYucca/YumeBox/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/internal/model"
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
		if err := writeInstallConfig(installConfig{Token: token, UserRoot: dataRoot}); err != nil {
			return err
		}
		if err := installOSService(exe); err != nil {
			return err
		}
		if err := waitService(dataRoot, 12*time.Second); err != nil {
			return fmt.Errorf("内核服务已安装但未能启动 · %w", err)
		}
		return nil
	case "uninstall":
		if err := uninstallOSService(); err != nil {
			return err
		}
		err := removeInstallConfig()
		for _, name := range serviceBinaries() {
			if e := os.Remove(filepath.Join(serviceRoot(), name)); e != nil && !errors.Is(e, os.ErrNotExist) {
				err = errors.Join(err, e)
			}
		}
		return err
	default:
		return errors.New("未知的提权操作")
	}
}

func waitService(userRoot string, timeout time.Duration) error {
	client := NewClient(userRoot)
	deadline := time.Now().Add(timeout)
	var last error
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
		err := client.Ping(ctx)
		cancel()
		if err == nil {
			return nil
		}
		last = err
		if time.Now().After(deadline) {
			return last
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func serviceBinaries() []string {
	name := "yumebox-service"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return []string{name, kernel.BinaryName(model.KernelAlpha), kernel.BinaryName(model.KernelMeta)}
}

// A service must keep working after a portable app is moved or its mount
// disappears. Only the elevated installer can replace these three files.
func stageBinaries(exe string) (string, error) {
	assets := filepath.Dir(exe)
	if runtime.GOOS == "darwin" && filepath.Base(assets) == "MacOS" {
		assets = filepath.Join(filepath.Dir(assets), "Resources")
	}
	names := serviceBinaries()
	for i, name := range names {
		src := exe
		if i != 0 {
			src = filepath.Join(assets, name)
		}
		info, err := os.Lstat(src)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return "", fmt.Errorf("无效的程序文件 · %s", name)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return "", err
		}
		if err := writeFileAtomic(filepath.Join(serviceRoot(), name), data, 0o700); err != nil {
			return "", fmt.Errorf("安装 %s 失败 · %w", name, err)
		}
	}
	return filepath.Join(serviceRoot(), names[0]), nil
}
