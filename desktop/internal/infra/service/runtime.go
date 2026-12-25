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
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/config"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/geo"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/runtimefiles"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/google/uuid"
)

var providerPath = regexp.MustCompile(`^(local-[0-9a-f]{32}|http-[0-9a-f]{32}[.](yaml|mrs))$`)

// Neither the executable nor the writable home may come from an IPC caller.
// Reapply desktop-owned settings for both launch and reload.
func (d *daemon) prepare(spec *model.CoreSpec) error {
	st := spec.State
	addr, err := netip.ParseAddrPort(st.Endpoint)
	if err != nil || addr.Addr().String() != "127.0.0.1" || addr.Port() == 0 ||
		st.Port < 1 || st.Port > 65535 || st.Port == int(addr.Port()) || len(st.Secret) != 64 {
		return errors.New("内核监听地址无效")
	}
	local := runtime.GOOS == "darwin" && st.Mode == model.CoreOnly
	// An empty library runs a local kernel without a profile ID.
	validID := local && st.ProfileID == "" || len(st.ProfileID) == 36 && uuid.Validate(st.ProfileID) == nil
	if !model.ValidKernel(spec.Kernel) || st.Mode != model.Tun && !local || st.Kernel != spec.Kernel || !validID {
		return errors.New("内核服务启动参数无效")
	}
	spec.Executable, err = (kernel.Manager{}).Executable("", serviceRoot(), spec.Kernel)
	if err != nil {
		if spec.Kernel != model.KernelAlpha {
			return errors.New("内核服务未包含所选内核，请在内核设置中修复内核服务或切回 Mihomo Alpha")
		}
		return err
	}
	var doc map[string]any
	if len(spec.Config) > 32<<20 || json.Unmarshal(spec.Config, &doc) != nil || doc == nil {
		return errors.New("内核配置无效")
	}
	settings := model.Settings{Network: st.Mode, Port: st.Port, AllowLAN: spec.AllowLAN, Tunnel: spec.Tunnel}
	if err := config.PrepareConfig(doc, settings, st.Endpoint, st.Secret); err != nil {
		return err
	}
	spec.Config, err = json.Marshal(doc)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(d.userRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	spec.Home = filepath.Join(serviceRoot(), "work")
	prefix := "providers/" + st.ProfileID + "/"
	if err := os.MkdirAll(filepath.Join(spec.Home, "providers", st.ProfileID), 0o700); err != nil {
		return err
	}
	for _, name := range geo.Names {
		if err := stageResource(root, spec.Home, geo.RuntimeName(name), false); err != nil {
			return err
		}
	}
	for _, field := range []string{"proxy-providers", "rule-providers"} {
		entries, _ := doc[field].(map[string]any)
		for _, raw := range entries {
			item, _ := raw.(map[string]any)
			kind, _ := item["type"].(string)
			if strings.EqualFold(kind, "inline") {
				continue
			}
			name, _ := item["path"].(string)
			tail, ok := strings.CutPrefix(name, prefix)
			if !ok || !providerPath.MatchString(tail) {
				return errors.New("Provider 路径无效")
			}
			if err := stageResource(root, spec.Home, name, strings.EqualFold(kind, "http")); err != nil {
				return err
			}
		}
	}
	return nil
}

// Keep newer HTTP caches owned by the service. Local attachments have
// content-derived names and Geo copies retain the source timestamp.
func stageResource(root *os.Root, home, name string, remote bool) error {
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
		if (remote && old.ModTime().After(info.ModTime())) || (old.ModTime().Equal(info.ModTime()) && old.Size() == info.Size()) {
			return nil
		}
	}
	return runtimefiles.Copy(src, info, dest)
}
