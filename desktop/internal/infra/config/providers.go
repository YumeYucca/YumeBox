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

package config

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/google/uuid"
)

func validProfileID(id string) bool {
	return len(id) == 36 && uuid.Validate(id) == nil
}

// stageProviders prepares immutable local copies and stable paths for every
// provider before the compiled config is handed to the kernel.
func stageProviders(home string, p profile.Profile, cfg map[string]any) error {
	return prepareProviders(home, p, cfg, true)
}

func prepareProviders(home string, p profile.Profile, cfg map[string]any, stage bool) error {
	if stage {
		if err := p.CheckFiles(); err != nil {
			return err
		}
	}
	for _, field := range []string{"proxy-providers", "rule-providers"} {
		entries, _ := cfg[field].(map[string]any)
		for name, raw := range entries {
			item, ok := raw.(map[string]any)
			if !ok {
				return fmt.Errorf("%s.%s 格式无效", field, name)
			}
			kind, _ := item["type"].(string)
			if strings.EqualFold(kind, "inline") {
				continue
			}
			if strings.EqualFold(kind, "file") {
				if !stage {
					continue
				}
				path, _ := item["path"].(string)
				tail := providerTail(path)
				if tail == "" {
					return fmt.Errorf("%s.%s 路径无效", field, name)
				}
				data, _, found := providerFile(p.Files, tail)
				if !found {
					return fmt.Errorf("请在编辑器中为 %s 添加文件 %s", name, tail)
				}
				digest := sha256.Sum256(data)
				rel := filepath.ToSlash(filepath.Join("providers", p.ID, fmt.Sprintf("local-%x", digest[:16])))
				dest, err := providerDest(home, rel)
				if err != nil {
					return err
				}
				if err = os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
					return err
				}
				if err = stageFile(dest, data); err != nil {
					return err
				}
				item["path"] = rel
				continue
			}
			source, _ := item["url"].(string)
			ext := "yaml"
			if field == "rule-providers" {
				if format, _ := item["format"].(string); strings.EqualFold(format, "mrs") {
					ext = "mrs"
				}
			}
			hash := sha256.Sum256([]byte(field + "/" + name + "\x00" + source))
			rel := filepath.ToSlash(filepath.Join("providers", p.ID, fmt.Sprintf("http-%x.%s", hash[:16], ext)))
			if stage {
				dest, err := providerDest(home, rel)
				if err != nil {
					return err
				}
				if err = os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
					return err
				}
			}
			item["path"] = rel
		}
	}
	return nil
}

func providerTail(path string) string {
	normalized := strings.TrimPrefix(filepath.ToSlash(path), "./")
	return trimProviderContainers(normalized)
}

func providerDest(home, path string) (string, error) {
	rel := filepath.FromSlash(path)
	if path == "" || !filepath.IsLocal(rel) {
		return "", errors.New("Provider 路径无效")
	}
	base := filepath.Join(home, "providers")
	dest := filepath.Join(home, rel)
	check, err := filepath.Rel(base, dest)
	if err != nil || check == "." || check == ".." || strings.HasPrefix(check, ".."+string(filepath.Separator)) {
		return "", errors.New("Provider 路径无效")
	}
	return dest, nil
}

func trimProviderContainers(path string) string {
	for {
		index := strings.IndexByte(path, '/')
		if index < 0 {
			return path
		}
		switch path[:index] {
		case "providers", "provider", "clash", "ruleset", "rules", "proxies":
			path = path[index+1:]
		default:
			return path
		}
	}
}

func providerFile(files map[string][]byte, tail string) ([]byte, string, bool) {
	ext := filepath.Ext(tail)
	var fallback string
	for _, key := range slices.Sorted(maps.Keys(files)) {
		data := files[key]
		normalized := strings.TrimPrefix(filepath.ToSlash(key), "./")
		trimmed := trimProviderContainers(normalized)
		if trimmed == tail {
			return data, key, true
		}
		if fallback == "" && ext != "" && trimmed+ext == tail {
			fallback = key
		}
	}
	if fallback != "" {
		return files[fallback], fallback, true
	}
	return nil, "", false
}

func stageFile(dest string, data []byte) error {
	old, err := os.ReadFile(dest)
	if err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(dest), ".provider-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(data)
	closeErr := temp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), dest)
}
