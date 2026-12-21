//go:build linux

// SPDX-License-Identifier: AGPL-3.0-only

package service

import "path/filepath"

const (
	linuxUnitName = "yumebox.service"
	linuxRoot     = "/var/lib/yumebox"
)

func serviceRoot() string         { return linuxRoot }
func serviceConfigPath() string   { return filepath.Join(linuxRoot, "service.json") }
func socketPath() string          { return "/run/yumebox/service.sock" }
func supportedPlatform() bool     { return true }
func platformServiceName() string { return linuxUnitName }
func linuxUnitPath() string       { return "/etc/systemd/system/" + linuxUnitName }
