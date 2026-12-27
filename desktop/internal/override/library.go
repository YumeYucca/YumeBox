// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package override

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/google/uuid"
)

type BuiltIn struct {
	ID, Name, Filename, Ext string
}

// The package stages these files directly from the Android asset directory.
var builtIns = [...]BuiltIn{
	{"builtin-prevent-dns-leak", "防止 DNS 泄露", "prevent_dns_leak.js", "js"},
	{"builtin-add-direct-rules", "添加直连规则", "add_direct_rules.yaml", "yaml"},
	{"builtin-pudding-dog", "布丁狗的订阅转换", "pudding_dog.yaml", "yaml"},
	{"builtin-acl4ssr-online-full", "ACL4SSR Online Full", "acl4ssr_online_full.yaml", "yaml"},
}

func BuiltIns() []BuiltIn { return slices.Clone(builtIns[:]) }

func (b BuiltIn) Read(assets string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(assets, "overrides", "builtin", b.Filename))
	if err != nil {
		return "", fmt.Errorf("%s · %w", b.Name, err)
	}
	return string(raw), nil
}

func Import(path string) (model.OverrideFile, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		ext = "yaml"
	case ".js":
		ext = "js"
	default:
		return model.OverrideFile{}, errors.New("请选择 YAML 或 JavaScript 覆写文件")
	}
	f, err := os.Open(path)
	if err != nil {
		return model.OverrideFile{}, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, model.MaxSize+1))
	if err != nil {
		return model.OverrideFile{}, err
	}
	name := filepath.Base(path)
	file := model.OverrideFile{ID: uuid.NewString(), Name: name, Ext: ext, Content: string(raw)}
	return file, ValidateFile(file)
}

func ValidateFile(file model.OverrideFile) error {
	if len(file.Content) > model.MaxSize || strings.TrimSpace(file.Content) == "" {
		return errors.New("覆写为空或超过 32 MiB")
	}
	if !utf8.ValidString(file.Content) {
		return errors.New("配置与覆写必须使用 UTF-8 编码")
	}
	switch file.Ext {
	case "yaml":
		return validateYAML(file.Content)
	case "js":
		return nil
	default:
		return errors.New("请选择 YAML 或 JavaScript 覆写文件")
	}
}

// ExecutionChanged ignores catalog edits unused by this profile and disabled rows.
func ExecutionChanged(before, after *model.OverrideLibrary, profileID string) bool {
	enabled := func(l *model.OverrideLibrary) []string {
		var ids []string
		for _, binding := range l.Bindings(profileID) {
			if binding.Enabled {
				ids = append(ids, binding.ID)
			}
		}
		return ids
	}
	ids := enabled(before)
	if !slices.Equal(ids, enabled(after)) {
		return true
	}
	for _, id := range ids {
		old, _ := before.Find(id)
		next, _ := after.Find(id)
		if old.Ext != next.Ext || old.Content != next.Content {
			return true
		}
	}
	return false
}

func Resolve(assets, profileID string, cfg model.Settings) ([]Input, error) {
	var chain []Input
	if strings.TrimSpace(cfg.DefaultOverride) != "" {
		if err := ValidateNativePatch(cfg.DefaultOverride); err != nil {
			return nil, err
		}
		chain = append(chain, Input{Ext: "yaml", Content: cfg.DefaultOverride})
	}
	bindings := cfg.OverrideLibrary.Bindings(profileID)
	seen := make(map[string]bool, len(bindings))
	for _, binding := range bindings {
		if !binding.Enabled || seen[binding.ID] {
			continue
		}
		seen[binding.ID] = true
		if file, ok := cfg.OverrideLibrary.Find(binding.ID); ok {
			chain = append(chain, Input{Ext: file.Ext, Content: file.Content})
			continue
		}
		i := slices.IndexFunc(builtIns[:], func(item BuiltIn) bool { return item.ID == binding.ID })
		if i < 0 {
			return nil, fmt.Errorf("覆写不存在 · %s", binding.ID)
		}
		item := builtIns[i]
		content, err := item.Read(assets)
		if err != nil {
			return nil, err
		}
		chain = append(chain, Input{Ext: item.Ext, Content: content})
	}
	return chain, nil
}
