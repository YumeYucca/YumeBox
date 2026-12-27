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

package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/config"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/geo"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/runtimefiles"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/google/uuid"
)

// Neither the executable nor the writable home may come from an IPC caller.
// Validate the compiled document without applying Desktop defaults again.
func (d *daemon) prepare(spec *model.CoreSpec) error {
	st := spec.State
	if !kernel.ValidEndpoint(st.Endpoint) {
		return errors.New("内核监听地址无效")
	}
	local := runtime.GOOS == "darwin" && st.Mode == model.CoreOnly
	// An empty library runs a local kernel without a profile ID.
	validID := local && st.ProfileID == "" || len(st.ProfileID) == 36 && uuid.Validate(st.ProfileID) == nil
	if !model.ValidKernel(spec.Kernel) || st.Mode != model.Tun && !local || st.Kernel != spec.Kernel || !validID {
		return errors.New("内核服务启动参数无效")
	}
	var err error
	spec.Executable, err = (kernel.Manager{}).Executable("", serviceRoot(), spec.Kernel)
	if err != nil {
		if spec.Kernel != model.KernelAlpha {
			return errors.New("内核服务未包含所选内核，请在内核设置中修复内核服务或切回 Mihomo Alpha")
		}
		return err
	}
	if len(spec.Config) > 32<<20 {
		return errors.New("内核配置无效")
	}
	doc, err := config.ParseRuntime(spec.Config)
	if err != nil {
		return err
	}
	port, tun, err := config.RuntimeNetwork(doc)
	if err != nil || port != st.Port || doc["port"] != st.HTTPPort || doc["socks-port"] != st.SOCKSPort ||
		config.MixedHost(doc) != st.MixedHost || tun != model.UsesTun(st.Mode) {
		return errors.New("内核监听地址无效")
	}
	if err := config.ValidateRuntime(doc); err != nil {
		return err
	}
	root, err := os.OpenRoot(d.userRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	spec.Home = config.ProfileHome(serviceRoot(), st.ProfileID)
	if err := os.MkdirAll(spec.Home, 0700); err != nil {
		return err
	}
	for _, name := range geo.Names {
		if err := stageResource(root, spec.Home, geo.RuntimeName(name), false, false); err != nil {
			return err
		}
	}
	profileRoot, err := root.OpenRoot(config.ProfileHome(".", st.ProfileID))
	if err != nil {
		return err
	}
	defer profileRoot.Close()
	for _, field := range []string{"proxy-providers", "rule-providers"} {
		entries, _ := doc[field].(map[string]any)
		for _, raw := range entries {
			item, _ := raw.(map[string]any)
			kind, _ := item["type"].(string)
			if strings.EqualFold(kind, "inline") {
				continue
			}
			path, _ := item["path"].(string)
			remote := strings.EqualFold(kind, "http")
			if remote && path == "" {
				continue // Mihomo owns the implicit cache path.
			}
			name, err := model.ProviderPath(path)
			if err != nil || !filepath.IsLocal(name) || !remote && !strings.EqualFold(kind, "file") {
				return errors.New("Provider 路径无效")
			}
			if err := os.MkdirAll(filepath.Join(spec.Home, filepath.Dir(name)), 0700); err != nil {
				return err
			}
			if err := stageResource(profileRoot, spec.Home, name, remote, !remote); err != nil {
				return err
			}
		}
	}
	return nil
}

// Keep newer HTTP caches owned by the service. A file attachment can
// change content without changing its configured path.
func stageResource(root *os.Root, home, name string, remote, attachment bool) error {
	src, err := root.Open(name)
	if remote && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 128<<20 {
		return fmt.Errorf("内核资源无效 · %s", name)
	}
	dest := filepath.Join(home, name)
	if old, err := os.Stat(dest); err == nil {
		if !attachment && (old.ModTime().After(info.ModTime()) || old.ModTime().Equal(info.ModTime()) && old.Size() == info.Size()) {
			return nil
		}
	}
	return runtimefiles.Copy(src, info, dest)
}
