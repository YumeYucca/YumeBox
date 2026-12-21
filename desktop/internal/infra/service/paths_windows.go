//go:build windows

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"os"
	"path/filepath"
)

const windowsServiceName = "YumeBoxService"

func serviceRoot() string {
	if dir := os.Getenv("ProgramData"); dir != "" {
		return filepath.Join(dir, "YumeBox")
	}
	return `C:\ProgramData\YumeBox`
}

func serviceConfigPath() string { return filepath.Join(serviceRoot(), "service.json") }
func socketPath() string        { return `\\.\pipe\yumebox-service` }
func supportedPlatform() bool   { return true }
func platformServiceName() string {
	return windowsServiceName
}
