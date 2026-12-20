// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/profile"
)

// Give each revision its own immutable file so an unsuccessful update cannot
// overwrite a provider that the previous core still reads.
func stageProviders(home string, p profile.Profile, cfg map[string]any) error {
	if err := p.CheckFiles(); err != nil {
		return err
	}
	for _, field := range []string{"proxy-providers", "rule-providers"} {
		entries, _ := cfg[field].(map[string]any)
		for name, raw := range entries {
			item, ok := raw.(map[string]any)
			if !ok || item["type"] != "file" {
				continue
			}
			path, _ := item["path"].(string)
			dest, tail, err := providerDest(home, path)
			if err != nil {
				return err
			}
			data, key, found := providerFile(p.Files, tail)
			if !found {
				return fmt.Errorf("请在编辑器中为 %s 添加文件 %s", name, tail)
			}
			if err = stageFile(dest, data); err != nil {
				return err
			}
			_ = key
		}
	}
	return nil
}

func providerDest(home, path string) (string, string, error) {
	slash := filepath.ToSlash(path)
	const marker = "/providers/"
	index := strings.Index(slash, marker)
	if index < 0 {
		return "", "", errors.New("Provider 路径无效")
	}
	rel := slash[index+1:]
	parts := strings.SplitN(strings.TrimPrefix(rel, "providers/"), "/", 2)
	if len(parts) != 2 || parts[1] == "" {
		return "", "", errors.New("Provider 路径无效")
	}
	base := filepath.Join(home, "providers")
	dest := filepath.Join(base, filepath.FromSlash(parts[0]), filepath.FromSlash(parts[1]))
	check, err := filepath.Rel(base, dest)
	if err != nil || check == "." || check == ".." || strings.HasPrefix(check, ".."+string(filepath.Separator)) {
		return "", "", errors.New("Provider 路径无效")
	}
	return dest, filepath.ToSlash(parts[1]), nil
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
	for key, data := range files {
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
