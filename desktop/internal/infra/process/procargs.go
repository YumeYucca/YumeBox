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

package process

import (
	"bytes"
	"path/filepath"
)

// parseProcArgs2ExecPath extracts the kernel-recorded executable path from a
// macOS KERN_PROCARGS2 sysctl payload (4-byte argc followed by a NUL-terminated
// executable path).
func parseProcArgs2ExecPath(raw []byte) string {
	if len(raw) <= 4 {
		return ""
	}
	rest := raw[4:]
	end := bytes.IndexByte(rest, 0)
	if end <= 0 {
		return ""
	}
	return string(rest[:end])
}

func sameExecutablePath(actual, expected string) bool {
	if actual == "" || expected == "" {
		return false
	}
	cleanActual := filepath.Clean(actual)
	cleanExpected := filepath.Clean(expected)
	if cleanActual == cleanExpected {
		return true
	}
	resolvedActual, errA := filepath.EvalSymlinks(cleanActual)
	resolvedExpected, errE := filepath.EvalSymlinks(cleanExpected)
	if errA == nil && errE == nil {
		return resolvedActual == resolvedExpected
	}
	return false
}
