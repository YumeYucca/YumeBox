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
	"debug/buildinfo"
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

// Manager resolves bundled and user-installed Mihomo builds.
type Manager struct{}

var (
	versionsMu sync.Mutex
	versions   = map[string]string{}
	detecting  = map[string]bool{}
	versionGen = map[string]uint64{}
)

var errNotMihomo = errors.New("无法识别为 Mihomo，请选择保留 Go 构建信息的 Mihomo 可执行文件")

// Check the entry point without executing an unknown file. Build metadata
// identifies the core family, not the authenticity of a build.
func checkMihomo(src *os.File) error {
	info, err := buildinfo.Read(src)
	if err != nil || info.Path != "github.com/metacubex/mihomo" {
		return errNotMihomo
	}
	return nil
}

// UserDir stores user-imported kernels under the writable app data directory.
func UserDir(root string) string {
	if root == "" {
		return ""
	}
	return filepath.Join(root, "kernels")
}

func Stage(assets, dir string) error {
	if dir == assets {
		return nil
	}
	for _, id := range model.KnownKernels() {
		name := BinaryName(id)
		src, err := os.Open(filepath.Join(assets, name))
		if err != nil {
			if id == model.KernelAlpha {
				return err
			}
			continue
		}
		info, statErr := src.Stat()
		if statErr != nil {
			src.Close()
			if id == model.KernelAlpha {
				return statErr
			}
			continue
		}
		dest := filepath.Join(dir, name)
		if st, err := os.Lstat(dest); err == nil && st.Mode().IsRegular() && st.Size() == info.Size() && st.ModTime().Equal(info.ModTime()) {
			src.Close()
			continue
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			src.Close()
			return err
		}
		copyErr := runtimefiles.Copy(src, info, dest)
		src.Close()
		if copyErr != nil && id == model.KernelAlpha {
			return copyErr
		}
	}
	return nil
}

func (Manager) Label(root, assets, id string) string {
	if !model.ValidKernel(id) {
		id = model.KernelAlpha
	}
	label := model.KernelName(id)
	// Keep build metadata reads in the background version probe, not the UI.
	path, err := resolvePath(root, assets, id)
	if err != nil {
		return label
	}
	version := executableVersion(path, id)
	if version == "" {
		return label
	}
	return label + " · " + version
}

func (m Manager) List(root, assets string) []model.KernelInfo {
	ids := model.KnownKernels()
	items := make([]model.KernelInfo, 0, len(ids))
	for _, id := range ids {
		info := model.KernelInfo{
			ID:      id,
			Name:    model.KernelName(id),
			Bundled: id == model.KernelAlpha,
			Online:  isOnlineKernel(id),
		}
		if path, err := m.Executable(root, assets, id); err == nil {
			info.Available = true
			info.Path = path
			info.Version = executableVersion(path, id)
		} else if errors.Is(err, errNotMihomo) {
			info.Incompatible = true
		}
		items = append(items, info)
	}
	return items
}

func (Manager) Import(root, id, source string) error {
	if !model.ValidKernel(id) || id == model.KernelAlpha {
		return errors.New("仅支持导入非内置内核槽位")
	}
	if root == "" {
		return errors.New("无效的数据目录")
	}
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("所选内核文件无效")
	}
	if err := checkMihomo(src); err != nil {
		return err
	}
	dir := UserDir(root)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	dest := filepath.Join(dir, BinaryName(id))
	if err := runtimefiles.Copy(src, info, dest); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(dest, 0o755); err != nil {
			_ = os.Remove(dest)
			return err
		}
	}
	clearVersionCache(dest)
	return nil
}

func (Manager) Remove(root, id string) error {
	if !model.ValidKernel(id) || id == model.KernelAlpha {
		return errors.New("内置内核不可移除")
	}
	if root == "" {
		return nil
	}
	dest := filepath.Join(UserDir(root), BinaryName(id))
	clearVersionCache(dest)
	if err := os.Remove(dest); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func clearVersionCache(path string) {
	versionsMu.Lock()
	versionGen[path]++
	delete(versions, path)
	delete(detecting, path)
	versionsMu.Unlock()
}

// executableVersion reads the cached version without ever waiting on a
// subprocess: Label runs while the UI builds a frame. The first call probes
// in the background; the next frame after it finishes shows the version.
func executableVersion(executable, id string) string {
	versionsMu.Lock()
	version, ok := versions[executable]
	if !ok && !detecting[executable] {
		detecting[executable] = true
		gen := versionGen[executable]
		go detectVersion(executable, id, gen)
	}
	versionsMu.Unlock()
	return version
}

func detectVersion(executable, id string, gen uint64) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var version string
	if checkExecutable(executable) == nil && checkBuild(executable, id) == nil {
		if raw, err := Version(ctx, executable); err == nil {
			version = parseVersionBanner(raw, id)
		}
	}
	versionsMu.Lock()
	if versionGen[executable] == gen {
		versions[executable] = version
		delete(detecting, executable)
	}
	versionsMu.Unlock()
}

func parseVersionBanner(raw, id string) string {
	if raw == "" {
		return ""
	}
	for _, field := range strings.Fields(raw) {
		if id == model.KernelAlpha {
			if value, ok := strings.CutPrefix(field, model.KernelAlpha+"-"); ok && value != "" {
				return value
			}
		}
		if strings.HasPrefix(field, "v") && len(field) > 1 && field[1] >= '0' && field[1] <= '9' {
			return field
		}
		if strings.HasPrefix(field, "alpha-") && len(field) > len("alpha-") {
			return field
		}
	}
	return trimTailRunes(raw, 36)
}

func (Manager) Executable(root, assets, id string) (string, error) {
	if !model.ValidKernel(id) {
		id = model.KernelAlpha
	}
	path, err := resolvePath(root, assets, id)
	if err != nil {
		return "", err
	}
	if err := checkBuild(path, id); err != nil {
		return "", err
	}
	return path, nil
}

func checkBuild(path, id string) error {
	if id == model.KernelAlpha {
		return nil
	}
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	return checkMihomo(src)
}

func resolvePath(root, assets, id string) (string, error) {
	name := BinaryName(id)
	if id != model.KernelAlpha && root != "" {
		userPath := filepath.Join(UserDir(root), name)
		if err := checkExecutable(userPath); err == nil {
			return userPath, nil
		}
	}
	if assets != "" {
		path := filepath.Join(assets, name)
		if err := checkExecutable(path); err == nil {
			return path, nil
		} else if id == model.KernelAlpha {
			return "", err
		}
	}
	return "", errors.New("找不到所选内核程序，请导入内核或切回 Mihomo Alpha")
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
