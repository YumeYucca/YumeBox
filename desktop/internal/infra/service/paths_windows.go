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
