// SPDX-License-Identifier: AGPL-3.0-only
package override

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/YumeYucca/YumeBox/internal/profile"
	"go.yaml.in/yaml/v3"
)

// Compiler calls the Rust override compiler through its shared-library C ABI.
type Compiler struct{ Path, Root string }

// LibraryPath returns the staged shared library name for the current platform.
func LibraryPath(dir string) string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(dir, "override.dll")
	case "darwin":
		return filepath.Join(dir, "liboverride.dylib")
	default:
		return filepath.Join(dir, "liboverride.so")
	}
}

type spec struct {
	Path string `json:"path"`
	Ext  string `json:"ext"`
}

type Result struct {
	Success     bool     `json:"success"`
	ConfigRaw   string   `json:"configRaw"`
	Warnings    []string `json:"warnings"`
	Fingerprint string   `json:"fingerprint"`
	Error       string   `json:"error"`
}

func (c Compiler) library() (*library, error) {
	path := c.Path
	if path == "" {
		path = LibraryPath(".")
	}
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("找不到 Rust 配置编译器，请使用完整桌面安装包")
		}
		return nil, errors.New("配置编译器未返回有效结果")
	}
	lib, err := openLibrary(path)
	if err != nil {
		return nil, errors.New("配置编译器未返回有效结果")
	}
	return lib, nil
}

// Compile in an isolated work directory. Only the source (ciphertext for AGE)
// and user-owned overrides go on disk.
func (c Compiler) Compile(ctx context.Context, p profile.Profile, key, profileDir, runMode string, disable bool, runtimeOverride []byte) (map[string]any, []string, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	lib, err := c.library()
	if err != nil {
		return nil, nil, err
	}
	dir, err := os.MkdirTemp(c.Root, "compile-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, p.Content, 0600); err != nil {
		return nil, nil, err
	}
	chain := []spec{}
	if !disable {
		for i, o := range p.Overrides {
			if o.Disabled {
				continue
			}
			if o.Ext != "yaml" && o.Ext != "js" {
				return nil, nil, errors.New("覆写格式无效")
			}
			target := filepath.Join(dir, fmt.Sprintf("%d.%s", i, o.Ext))
			if err := os.WriteFile(target, []byte(o.Text), 0600); err != nil {
				return nil, nil, err
			}
			chain = append(chain, spec{target, o.Ext})
		}
	}
	if len(runtimeOverride) > 0 {
		target := filepath.Join(dir, "runtime.yaml")
		if err := os.WriteFile(target, runtimeOverride, 0600); err != nil {
			return nil, nil, err
		}
		chain = append(chain, spec{target, "yaml"})
	}
	if profileDir == "" {
		profileDir = dir
	}
	if runMode == "" {
		runMode = "vpn"
	}
	request := map[string]any{"profileUuid": p.ID, "profileDir": profileDir, "profilePath": path, "overrides": chain, "ageSecretKey": key, "runMode": runMode, "skipRuntimePatches": false, "preview": false}
	input, err := json.Marshal(request)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	data, err := lib.compileRaw(string(input))
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if err != nil {
		return nil, nil, errors.New("配置编译器未返回有效结果")
	}
	var result Result
	if json.Unmarshal([]byte(data), &result) != nil {
		return nil, nil, errors.New("配置编译器未返回有效结果")
	}
	if !result.Success {
		if p.Encrypted() {
			return nil, nil, errors.New("加密配置编译失败，请检查 AGE 密钥和覆写")
		}
		return nil, nil, fmt.Errorf("配置编译失败 · %.320s", result.Error)
	}
	var config map[string]any
	if err := json.Unmarshal([]byte(result.ConfigRaw), &config); err != nil || config == nil {
		return nil, nil, errors.New("运行配置格式错误")
	}
	return config, result.Warnings, nil
}

// YAMLToJSON parses the original source for inspection without an executable helper.
func (c Compiler) YAMLToJSON(ctx context.Context, content []byte) (map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var parsed map[string]any
	if yaml.Unmarshal(content, &parsed) != nil || parsed == nil {
		return nil, errors.New("无法解析原始配置以比较差异")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return parsed, nil
}
