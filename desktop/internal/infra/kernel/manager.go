// SPDX-License-Identifier: AGPL-3.0-only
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

	"github.com/YumeYucca/YumeBox/internal/model"
)

// Manager resolves the two bundled official Mihomo executables.
type Manager struct{}

var (
	versionsMu sync.Mutex
	versions   = map[string]string{}
	detecting  = map[string]bool{}
)

func (Manager) Label(assets, id string) string {
	branch := model.NormalizeKernel(id)
	label := "Mihomo Alpha"
	if branch == model.KernelMeta {
		label = "Mihomo Meta"
	}
	if id != "" && id != branch {
		return label
	}
	version := executableVersion(filepath.Join(assets, BinaryName(branch)), branch)
	if version == "" {
		return label
	}
	return label + " · " + version
}

// executableVersion reads the cached version without ever waiting on a
// subprocess: Label runs while the UI builds a frame. The first call probes
// in the background; the next frame after it finishes shows the version.
func executableVersion(executable, branch string) string {
	versionsMu.Lock()
	version, ok := versions[executable]
	if !ok && !detecting[executable] {
		detecting[executable] = true
		go detectVersion(executable, branch)
	}
	versionsMu.Unlock()
	return version
}

func detectVersion(executable, branch string) {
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
			if value, ok := strings.CutPrefix(field, branch+"-"); ok && value != "" {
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

func (Manager) Executable(_, assets, id string) (string, error) {
	if id != "" && id != model.KernelAlpha && id != model.KernelMeta {
		return "", errors.New("不支持所选内核")
	}
	path := filepath.Join(assets, BinaryName(id))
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

func BinaryName(id string) string {
	branch := model.NormalizeKernel(id)
	if runtime.GOOS == "windows" {
		return "mihomo-" + branch + ".exe"
	}
	return "mihomo-" + branch
}
