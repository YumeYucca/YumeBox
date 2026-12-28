// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package override

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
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

func fileType(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".yaml", ".yml":
		return "yaml"
	case ".js":
		return "js"
	}
	return ""
}

func Import(filename string) (model.OverrideFile, error) {
	ext := fileType(filename)
	if ext == "" {
		return model.OverrideFile{}, errors.New("请选择 YAML 或 JavaScript 覆写文件")
	}
	f, err := os.Open(filename)
	if err != nil {
		return model.OverrideFile{}, err
	}
	defer f.Close()
	return readFile(f, filepath.Base(filename), ext)
}

func ImportURL(ctx context.Context, source string) (model.OverrideFile, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil || req.URL.Hostname() == "" || req.URL.User != nil || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
		return model.OverrideFile{}, errors.New("覆写链接无效")
	}
	resp, err := profile.Download(req)
	if err != nil {
		if ctx.Err() != nil {
			return model.OverrideFile{}, ctx.Err()
		}
		return model.OverrideFile{}, errors.New("覆写下载失败，请检查地址和网络")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return model.OverrideFile{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	name := profile.ParseContentDispositionFilename(resp.Header.Get("Content-Disposition"))
	if name == "" {
		name = resp.Request.URL.Path
	}
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "" || name == "." || name == "/" || name == ".." {
		name = req.URL.Hostname()
	}
	ext := fileType(name)
	if ext == "" {
		ext = fileType(resp.Request.URL.Path)
	}
	if ext == "" {
		ext = fileType(req.URL.Path)
	}
	if ext == "" {
		contentType := strings.ToLower(resp.Header.Get("Content-Type"))
		switch {
		case strings.Contains(contentType, "javascript"):
			ext = "js"
		case strings.Contains(contentType, "yaml"):
			ext = "yaml"
		}
	}
	return readFile(resp.Body, name, ext)
}

var scriptMain = regexp.MustCompile(`(?m)^\s*(?:async\s+)?(?:function\s+main\s*\(|(?:(?:const|let|var)\s+)?main\s*=)`)

func ImportContent(name, content string) (model.OverrideFile, error) {
	return readFile(strings.NewReader(content), name, fileType(name))
}

func readFile(r io.Reader, name, ext string) (model.OverrideFile, error) {
	raw, err := io.ReadAll(io.LimitReader(r, model.MaxSize+1))
	if err != nil {
		return model.OverrideFile{}, err
	}
	if len(raw) > model.MaxSize {
		return model.OverrideFile{}, errors.New("覆写为空或超过 32 MiB")
	}
	content := string(raw)
	if ext == "" {
		ext = "yaml"
		if scriptMain.MatchString(content) && validateYAML(content) != nil {
			ext = "js"
		}
	}
	if fileType(name) == "" {
		name += "." + ext
	}
	file := model.OverrideFile{ID: uuid.NewString(), Name: name, Ext: ext, Content: content}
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
