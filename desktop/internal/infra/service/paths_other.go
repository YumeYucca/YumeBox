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

//go:build !windows && !linux && !darwin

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
