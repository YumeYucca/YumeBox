//go:build windows

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

const windowsServiceName = "YumeBoxService"

func serviceRoot() string {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "YumeBoxService")
}

func serviceConfigPath() string { return filepath.Join(serviceRoot(), "service.json") }
func socketPath() string        { return `\\.\pipe\yumebox-service` }
func supportedPlatform() bool   { return true }
func platformServiceName() string {
	return windowsServiceName
}
