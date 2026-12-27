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

package kernel

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// A compile or preview allocates no listener or directory. Only Launch owns
// the endpoint. In particular, the service must not unlink a caller's path.
func Endpoint() string {
	if runtime.GOOS == "windows" {
		return `\\.\pipe\yumebox-core-` + rand.Text()
	}
	return "/tmp/yumebox-" + rand.Text() + "/client/api.sock"
}

func ValidEndpoint(path string) bool {
	prefix, suffix := "/tmp/yumebox-", "/client/api.sock"
	if runtime.GOOS == "windows" {
		prefix, suffix = `\\.\pipe\yumebox-core-`, ""
	}
	id, ok := strings.CutPrefix(path, prefix)
	id, tail := strings.CutSuffix(id, suffix)
	return ok && tail && len(id) >= 26 && len(id) <= 48 && strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == ""
}

// Mihomo makes the socket itself world writable. Restrict traversal to the
// desktop user, including when a privileged helper runs the core.
func PrepareEndpoint(path string, uid *uint32) (func(), error) {
	if !ValidEndpoint(path) {
		return nil, errors.New("内核监听地址无效")
	}
	if runtime.GOOS == "windows" {
		return func() {}, nil
	}
	dir := filepath.Dir(path)
	// Keep the outer directory owned by the launcher. A non-root client
	// must not be able to replace the socket parent with a symlink.
	parent := filepath.Dir(dir)
	if err := os.Mkdir(parent, 0711); err != nil {
		return nil, err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		_ = os.Remove(parent)
		return nil, err
	}
	cleanup := func() {
		_ = os.Remove(path)
		_ = os.Remove(dir)
		_ = os.Remove(parent)
	}
	if uid != nil {
		if err := os.Chmod(parent, 0711); err != nil {
			cleanup()
			return nil, err
		}
		if err := os.Chown(dir, int(*uid), -1); err != nil {
			cleanup()
			return nil, err
		}
	}
	return cleanup, nil
}
