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
)

func runService() error {
	if !supportedPlatform() {
		return errors.New("当前平台不支持内核服务")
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
	switch action {
	case "install", "restart":
		token, err := readToken(dataRoot)
		if err != nil {
			return errors.New("缺少服务令牌，请从应用主程序重试")
		}
		if err := writeInstallConfig(installConfig{Token: token}); err != nil {
			return err
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if resolved, resolveErr := filepath.EvalSymlinks(exe); resolveErr == nil {
			exe = resolved
		}
		if action == "install" {
			err = installOSService(exe)
		} else {
			err = restartOSService(exe)
		}
		if err != nil {
			return err
		}
		if err := waitService(dataRoot, 12*time.Second); err != nil {
			return fmt.Errorf("内核服务已安装但未能启动 · %w", err)
		}
		return nil
	case "uninstall":
		err := uninstallOSService()
		if cfgErr := removeInstallConfig(); cfgErr != nil && !errors.Is(cfgErr, os.ErrNotExist) {
			err = errors.Join(err, cfgErr)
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
