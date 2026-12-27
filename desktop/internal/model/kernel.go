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

package model

const (
	KernelAlpha       = "alpha"
	KernelAlphaLatest = "alpha-latest"
	KernelRelease     = "release"
	KernelSmart       = "smart"
	KernelCustom      = "custom"
)

// KernelInfo describes one Mihomo build in the desktop catalog.
type KernelInfo struct {
	ID           string
	Name         string
	Version      string
	Path         string
	Available    bool
	Incompatible bool
	Bundled      bool
	Online       bool
}

// KernelProgress reports the live stage and byte counts of a kernel download.
type KernelProgress struct {
	Stage string
	Done  int64
	Total int64
}

func KnownKernels() []string {
	return []string{KernelAlpha, KernelAlphaLatest, KernelRelease, KernelSmart, KernelCustom}
}

func ValidKernel(id string) bool {
	switch id {
	case KernelAlpha, KernelAlphaLatest, KernelRelease, KernelSmart, KernelCustom:
		return true
	default:
		return false
	}
}

func KernelName(id string) string {
	switch id {
	case KernelAlphaLatest:
		return "Mihomo Alpha (在线)"
	case KernelRelease:
		return "Mihomo Stable"
	case KernelSmart:
		return "Mihomo Smart"
	case KernelCustom:
		return "自定义 Mihomo"
	default:
		return "Mihomo Alpha"
	}
}
