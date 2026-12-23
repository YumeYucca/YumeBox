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
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	seeMaskNoCloseProcess = 0x00000040
	shellExecuteInfoSize  = uint32(unsafe.Sizeof(shellExecuteInfo{}))
)

type shellExecuteInfo struct {
	cbSize         uint32
	fMask          uint32
	hwnd           uintptr
	lpVerb         *uint16
	lpFile         *uint16
	lpParameters   *uint16
	lpDirectory    *uint16
	nShow          int32
	hInstApp       uintptr
	lpIDList       uintptr
	lpClass        *uint16
	hkeyClass      uintptr
	dwHotKey       uint32
	hIconOrMonitor uintptr
	hProcess       uintptr
}

var shellExecuteExW = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

func elevateRun(ctx context.Context, exe string, args []string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	dataRoot := ""
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--data-root" {
			dataRoot = args[i+1]
			break
		}
	}
	resultPath := ""
	if dataRoot != "" {
		resultPath = filepath.Join(dataRoot, "service-elevate.result")
		_ = os.Remove(resultPath)
	}
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return "", err
	}
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return "", err
	}
	parts := make([]string, len(args))
	for i, arg := range args {
		parts[i] = syscall.EscapeArg(arg)
	}
	parameters, err := windows.UTF16PtrFromString(strings.Join(parts, " "))
	if err != nil {
		return "", err
	}
	info := shellExecuteInfo{
		cbSize:       shellExecuteInfoSize,
		fMask:        seeMaskNoCloseProcess,
		lpVerb:       verb,
		lpFile:       file,
		lpParameters: parameters,
		nShow:        windows.SW_HIDE,
	}
	ok, _, errno := shellExecuteExW.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		if errors.Is(errno, windows.ERROR_CANCELLED) {
			return "", ErrElevationCanceled
		}
		if errors.Is(errno, windows.ERROR_ACCESS_DENIED) {
			return "", ErrElevationDenied
		}
		if errno != nil {
			return "", fmt.Errorf("请求管理员权限失败 · %w", errno)
		}
		return "", errors.New("请求管理员权限失败")
	}
	if info.hProcess == 0 {
		return "", errors.New("管理员授权进程未启动")
	}
	handle := windows.Handle(info.hProcess)
	defer windows.CloseHandle(handle)
	for {
		event, err := windows.WaitForSingleObject(handle, 200)
		if err != nil {
			return "", err
		}
		if event == windows.WAIT_OBJECT_0 {
			break
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}
	var code uint32
	if err := windows.GetExitCodeProcess(handle, &code); err != nil {
		return "", err
	}
	output := ""
	if resultPath != "" {
		if data, readErr := os.ReadFile(resultPath); readErr == nil {
			output = strings.TrimSpace(string(data))
		}
		_ = os.Remove(resultPath)
	}
	if code != 0 {
		if output == "" || output == "ok" {
			output = ""
		}
		return output, fmt.Errorf("管理员操作失败 (退出码 %d)", code)
	}
	return output, nil
}
