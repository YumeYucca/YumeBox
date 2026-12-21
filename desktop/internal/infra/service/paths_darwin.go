//go:build darwin

// SPDX-License-Identifier: AGPL-3.0-only

package service

import "path/filepath"

const (
	darwinLabel = "com.github.yumeyucca.yumebox.service"
	darwinRoot  = "/Library/Application Support/YumeBox"
)

func serviceRoot() string         { return darwinRoot }
func serviceConfigPath() string   { return filepath.Join(darwinRoot, "service.json") }
func socketPath() string          { return "/var/run/yumebox-service.sock" }
func supportedPlatform() bool     { return true }
func platformServiceName() string { return darwinLabel }
func darwinPlistPath() string {
	return "/Library/LaunchDaemons/" + darwinLabel + ".plist"
}
