//go:build !windows && !linux && !darwin

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"os"
	"path/filepath"
)

func serviceRoot() string         { return filepath.Join(os.TempDir(), "yumebox-service") }
func serviceConfigPath() string   { return filepath.Join(serviceRoot(), "service.json") }
func socketPath() string          { return filepath.Join(os.TempDir(), "yumebox-service.sock") }
func supportedPlatform() bool     { return false }
func platformServiceName() string { return "yumebox-service" }
