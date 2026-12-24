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
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/runtimefiles"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// Manager resolves the bundled Mihomo Alpha executable.
type Manager struct{}

var (
	versionsMu sync.Mutex
	versions   = map[string]string{}
	detecting  = map[string]bool{}
)

func Stage(assets, dir string) error {
	if dir == assets {
		return nil
	}
	name := BinaryName(model.KernelAlpha)
	src, err := os.Open(filepath.Join(assets, name))
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	dest := filepath.Join(dir, name)
	if st, err := os.Lstat(dest); err == nil && st.Mode().IsRegular() && st.Size() == info.Size() && st.ModTime().Equal(info.ModTime()) {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return runtimefiles.Copy(src, info, dest)
}

func (Manager) Label(assets string) string {
	const label = "Mihomo Alpha"
	version := executableVersion(filepath.Join(assets, BinaryName(model.KernelAlpha)))
	if version == "" {
		return label
	}
	return label + " · " + version
}

// executableVersion reads the cached version without ever waiting on a
// subprocess: Label runs while the UI builds a frame. The first call probes
// in the background; the next frame after it finishes shows the version.
func executableVersion(executable string) string {
	versionsMu.Lock()
	version, ok := versions[executable]
	if !ok && !detecting[executable] {
		detecting[executable] = true
		go detectVersion(executable)
	}
	versionsMu.Unlock()
	return version
}

func detectVersion(executable string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := checkExecutable(executable)
	var raw string
	if err == nil {
		raw, err = Version(ctx, executable)
	}
	version := ""
	if err == nil {
		for _, field := range strings.Fields(raw) {
			if value, ok := strings.CutPrefix(field, model.KernelAlpha+"-"); ok && value != "" {
				version = value
				break
			}
		}
	}
	versionsMu.Lock()
	versions[executable] = version
	delete(detecting, executable)
	versionsMu.Unlock()
}

func (Manager) Executable(assets string) (string, error) {
	path := filepath.Join(assets, BinaryName(model.KernelAlpha))
	if err := checkExecutable(path); err != nil {
		return "", err
	}
	return path, nil
}

func checkExecutable(path string) error {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return errors.New("找不到所选内核程序，请使用完整桌面安装包")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		return errors.New("所选内核程序不可执行")
	}
	return nil
}

func BinaryName(branch string) string {
	if runtime.GOOS == "windows" {
		return "mihomo-" + branch + ".exe"
	}
	return "mihomo-" + branch
}
