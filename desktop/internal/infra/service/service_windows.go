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

//go:build windows

package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"

	mygoadapter "github.com/YumeYucca/YumeBox/desktop/internal/infra/mygo"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

type windowsHandler struct {
	daemon *daemon
}

func runPlatformService(d *daemon) error {
	running, err := svc.IsWindowsService()
	if err != nil {
		return err
	}
	if !running {
		return serveForeground(d)
	}
	return svc.Run(windowsServiceName, &windowsHandler{daemon: d})
}

func (h *windowsHandler) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	const accepts = svc.AcceptStop | svc.AcceptShutdown
	status <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- serveIPC(ctx, func(conn io.ReadWriteCloser) {
			serveConn(h.daemon, conn)
		})
	}()
	status <- svc.Status{State: svc.Running, Accepts: accepts}
	for {
		select {
		case err := <-done:
			cancel()
			if err != nil {
				return false, 1
			}
			return false, 0
		case request := <-requests:
			switch request.Cmd {
			case svc.Interrogate:
				status <- request.CurrentStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				cancel()
				select {
				case <-done:
				case <-time.After(5 * time.Second):
				}
				h.daemon.shutdown()
				return false, 0
			}
		}
	}
}

func installOSService(exe string, cfg installConfig) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("连接服务管理器失败 · %w", err)
	}
	defer m.Disconnect()
	service, err := m.OpenService(windowsServiceName)
	if err != nil && !errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return err
	}
	if service != nil {
		defer service.Close()
		if err := stopWindowsService(service); err != nil {
			return err
		}
	}
	exe, err = stageBinaries(exe, cfg)
	if err != nil {
		return err
	}
	config := mgr.Config{
		DisplayName:  "YumeBox Kernel Service (" + mygoadapter.BuildLabel() + ")",
		Description:  "Runs Mihomo Alpha with system privileges for YumeBox TUN mode.",
		StartType:    mgr.StartAutomatic,
		ErrorControl: mgr.ErrorNormal,
	}
	if service != nil {
		current, err := service.Config()
		if err != nil {
			return err
		}
		current.BinaryPathName = syscall.EscapeArg(exe) + " --service"
		current.DisplayName = config.DisplayName
		current.Description = config.Description
		current.StartType = config.StartType
		if err := service.UpdateConfig(current); err != nil {
			return err
		}
		return service.Start()
	}
	service, err = m.CreateService(windowsServiceName, exe, config, "--service")
	if err != nil {
		return fmt.Errorf("创建 Windows 服务失败 · %w", err)
	}
	defer service.Close()
	if err := service.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return fmt.Errorf("启动 Windows 服务失败 · %w", err)
	}
	return nil
}

func uninstallOSService() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("连接服务管理器失败 · %w", err)
	}
	defer m.Disconnect()
	service, err := m.OpenService(windowsServiceName)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	defer service.Close()
	if err := stopWindowsService(service); err != nil {
		return err
	}
	if err := service.Delete(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_MARKED_FOR_DELETE) {
		return fmt.Errorf("删除 Windows 服务失败 · %w", err)
	}
	return nil
}

func stopWindowsService(service *mgr.Service) error {
	deadline := time.Now().Add(15 * time.Second)
	sent := false
	for time.Now().Before(deadline) {
		info, err := service.Query()
		if err != nil {
			return err
		}
		switch info.State {
		case svc.Stopped:
			return nil
		case svc.StartPending, svc.StopPending:
		default:
			if !sent {
				if _, err := service.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
					return err
				}
				sent = true
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	return errors.New("等待 Windows 内核服务停止超时")
}

func probePlatform() platformProbe {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return platformProbe{Detail: "无法访问服务管理器"}
	}
	defer windows.CloseServiceHandle(scm)
	name, err := windows.UTF16PtrFromString(windowsServiceName)
	if err != nil {
		return platformProbe{}
	}
	handle, err := windows.OpenService(scm, name, windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return platformProbe{}
	}
	if err != nil {
		return platformProbe{Detail: err.Error()}
	}
	defer windows.CloseServiceHandle(handle)
	var status windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(handle, &status); err != nil {
		return platformProbe{Installed: true, Detail: err.Error()}
	}
	return platformProbe{
		Installed: true,
		Running:   status.CurrentState == windows.SERVICE_RUNNING,
		Detail:    windowsServiceState(status.CurrentState),
	}
}

func windowsServiceState(state uint32) string {
	switch state {
	case windows.SERVICE_STOPPED:
		return "已停止"
	case windows.SERVICE_START_PENDING:
		return "启动中"
	case windows.SERVICE_STOP_PENDING:
		return "停止中"
	case windows.SERVICE_RUNNING:
		return "运行中"
	default:
		return ""
	}
}

func reportElevate(root string, err error) int {
	if root != "" {
		message := "ok"
		if err != nil {
			message = err.Error()
		}
		_ = writeElevateResult(root, []byte(message))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func writeElevateResult(root string, data []byte) error {
	if !filepath.IsAbs(root) {
		return errors.New("invalid data root")
	}
	ptr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return err
	}
	attrs, err := windows.GetFileAttributes(ptr)
	if err != nil {
		return err
	}
	if attrs&windows.FILE_ATTRIBUTE_DIRECTORY == 0 || attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return os.ErrPermission
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	const name = "service-elevate.result"
	if info, statErr := dir.Lstat(name); statErr == nil {
		if !info.Mode().IsRegular() {
			return os.ErrPermission
		}
		if rmErr := dir.Remove(name); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			return rmErr
		}
	}
	f, err := dir.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	return errors.Join(writeErr, syncErr, closeErr)
}
