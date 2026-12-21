//go:build windows

// SPDX-License-Identifier: AGPL-3.0-only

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

func installOSService(exe string) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("连接服务管理器失败 · %w", err)
	}
	defer m.Disconnect()
	if existing, openErr := m.OpenService(windowsServiceName); openErr == nil {
		if info, queryErr := existing.Query(); queryErr == nil && info.State != svc.Stopped {
			_, _ = existing.Control(svc.Stop)
			waitServiceStopped(existing, 10*time.Second)
		}
		_ = existing.Delete()
		_ = existing.Close()
		for range 25 {
			if probe, probeErr := m.OpenService(windowsServiceName); probeErr != nil {
				break
			} else {
				_ = probe.Close()
				time.Sleep(200 * time.Millisecond)
			}
		}
	}
	config := mgr.Config{
		DisplayName:  "YumeBox Kernel Service",
		Description:  "Runs the YumeBox Mihomo kernel with system privileges for TUN mode.",
		StartType:    mgr.StartAutomatic,
		ErrorControl: mgr.ErrorNormal,
	}
	service, err := m.CreateService(windowsServiceName, exe, config, "--service")
	if err != nil {
		return fmt.Errorf("创建 Windows 服务失败 · %w", err)
	}
	defer service.Close()
	if err := service.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return fmt.Errorf("启动 Windows 服务失败 · %w", err)
	}
	return nil
}

func restartOSService(exe string) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("连接服务管理器失败 · %w", err)
	}
	defer m.Disconnect()
	service, err := m.OpenService(windowsServiceName)
	if err != nil {
		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			return installOSService(exe)
		}
		return err
	}
	defer service.Close()
	if info, queryErr := service.Query(); queryErr == nil && info.State != svc.Stopped {
		_, _ = service.Control(svc.Stop)
		waitServiceStopped(service, 10*time.Second)
	}
	if current, cfgErr := service.Config(); cfgErr == nil {
		current.BinaryPathName = syscall.EscapeArg(exe) + " --service"
		_ = service.UpdateConfig(current)
	}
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
	if info, queryErr := service.Query(); queryErr == nil && info.State != svc.Stopped {
		_, _ = service.Control(svc.Stop)
		waitServiceStopped(service, 10*time.Second)
	}
	if err := service.Delete(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_MARKED_FOR_DELETE) {
		return fmt.Errorf("删除 Windows 服务失败 · %w", err)
	}
	return nil
}

func waitServiceStopped(service *mgr.Service, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		info, err := service.Query()
		if err == nil && info.State == svc.Stopped {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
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
		_ = os.WriteFile(filepath.Join(root, "service-elevate.result"), []byte(message), 0o600)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
