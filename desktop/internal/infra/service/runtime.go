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
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/infra/config"
	"github.com/YumeYucca/YumeBox/internal/infra/geo"
	"github.com/YumeYucca/YumeBox/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/google/uuid"
)

var providerPath = regexp.MustCompile(`^providers/(local-[0-9a-f]{32}|http-[0-9a-f]{32}[.](yaml|mrs))$`)

// Neither the executable nor the writable home may come from an IPC caller.
// Reapply desktop-owned settings for both launch and reload.
func (d *daemon) prepare(spec *model.CoreSpec) error {
	st := spec.State
	addr, err := netip.ParseAddrPort(st.Endpoint)
	if err != nil || addr.Addr().String() != "127.0.0.1" || addr.Port() == 0 ||
		st.Port < 1 || st.Port > 65535 || st.Port == int(addr.Port()) || len(st.Secret) != 64 {
		return errors.New("内核监听地址无效")
	}
	if spec.Kernel != model.KernelAlpha || st.Mode != model.Tun || st.Kernel != spec.Kernel || len(st.ProfileID) != 36 || uuid.Validate(st.ProfileID) != nil {
		return errors.New("内核服务启动参数无效")
	}
	spec.Executable, err = (kernel.Manager{}).Executable(serviceRoot())
	if err != nil {
		return err
	}
	var doc map[string]any
	if len(spec.Config) > 32<<20 || json.Unmarshal(spec.Config, &doc) != nil || doc == nil {
		return errors.New("内核配置无效")
	}
	settings := model.Settings{Network: model.Tun, Port: st.Port, Tunnel: spec.Tunnel}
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
	source, err := root.OpenRoot(filepath.Join("imported", st.ProfileID))
	if err != nil {
		return err
	}
	defer source.Close()
	spec.Home = filepath.Join(serviceRoot(), "profiles", st.ProfileID)
	if err := os.MkdirAll(filepath.Join(spec.Home, "providers"), 0o700); err != nil {
		return err
	}
	for _, name := range geo.Names {
		if err := stageResource(source, spec.Home, name, false); err != nil {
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
			if !providerPath.MatchString(name) {
				return errors.New("Provider 路径无效")
			}
			if err := stageResource(source, spec.Home, name, strings.EqualFold(kind, "http")); err != nil {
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
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".resource-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	n, err := io.Copy(tmp, io.LimitReader(src, info.Size()))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if n != info.Size() {
		return io.ErrUnexpectedEOF
	}
	if err := os.Chtimes(tmp.Name(), time.Now(), info.ModTime()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}
