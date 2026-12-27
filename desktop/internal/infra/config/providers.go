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
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/google/uuid"
)

func validProfileID(id string) bool {
	return len(id) == 36 && uuid.Validate(id) == nil
}

// Provider paths belong to the profile. Isolate the working directory
// instead of replacing each path with an app-generated filename.
func stageProviders(home string, p profile.Profile, cfg map[string]any) error {
	if err := p.CheckFiles(); err != nil {
		return err
	}
	for _, field := range []string{"proxy-providers", "rule-providers"} {
		entries, _ := cfg[field].(map[string]any)
		for name, raw := range entries {
			item, ok := raw.(map[string]any)
			if !ok {
				return fmt.Errorf("%s.%s 格式无效", field, name)
			}
			kind, _ := item["type"].(string)
			path := providerPath(item["path"])
			file := strings.EqualFold(kind, "file")
			if strings.EqualFold(kind, "inline") || !file && path == "" {
				continue
			}
			dest, err := providerDest(home, path)
			if err != nil {
				return fmt.Errorf("%s.%s 路径无效", field, name)
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
				return err
			}
			if file {
				data, ok := p.Files[strings.TrimPrefix(path, "./")]
				if !ok {
					data, _, ok = providerFile(p.Files, providerTail(path))
				}
				if !ok {
					return fmt.Errorf("请在编辑器中为 %s 添加文件 %s", name, providerTail(path))
				}
				if err = stageFile(dest, data); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func providerTail(path string) string {
	normalized := strings.TrimPrefix(filepath.ToSlash(path), "./")
	return trimProviderContainers(normalized)
}

// Mihomo's weak string decoder formats numbers before resolving file paths.
func providerPath(value any) string {
	switch value := value.(type) {
	case string:
		return value
	case int, int64, uint64:
		return fmt.Sprint(value)
	case float64:
		return strconv.FormatFloat(value, 'E', -1, 64)
	default:
		return ""
	}
}

func providerDest(home, path string) (string, error) {
	rel, err := model.ProviderPath(path)
	if err != nil || !filepath.IsLocal(filepath.FromSlash(rel)) {
		return "", errors.New("Provider 路径无效")
	}
	return filepath.Join(home, rel), nil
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
