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
)

func (Manager) Label(assets, id string) string {
	branch := model.NormalizeKernel(id)
	label := "Mihomo Alpha"
	if branch == model.KernelMeta {
		label = "Mihomo Meta"
	}
	executable, err := (Manager{}).Executable("", assets, id)
	if err != nil {
		return label
	}
	version := executableVersion(executable, branch)
	if version == "" {
		return label
	}
	return label + " · " + version
}

func executableVersion(executable, branch string) string {
	versionsMu.Lock()
	defer versionsMu.Unlock()
	if version, ok := versions[executable]; ok {
		return version
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	raw, err := Version(ctx, executable)
	if err != nil {
		versions[executable] = ""
		return ""
	}
	version := ""
	for _, field := range strings.Fields(raw) {
		if value, ok := strings.CutPrefix(field, branch+"-"); ok && value != "" {
			version = value
			break
		}
	}
	versions[executable] = version
	return version
}

func (Manager) Executable(_, assets, id string) (string, error) {
	if id != "" && id != model.KernelAlpha && id != model.KernelMeta {
		return "", errors.New("不支持所选内核")
	}
	path := filepath.Join(assets, BinaryName(id))
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		return "", errors.New("找不到所选内核程序，请使用完整桌面安装包")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		return "", errors.New("所选内核程序不可执行")
	}
	return path, nil
}

func BinaryName(id string) string {
	branch := model.NormalizeKernel(id)
	if runtime.GOOS == "windows" {
		return "mihomo-" + branch + ".exe"
	}
	return "mihomo-" + branch
}
