// SPDX-License-Identifier: AGPL-3.0-only
package override

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
)

type Compiler struct{ Path, Root string }

type spec struct {
	Path string `json:"path"`
	Ext  string `json:"ext"`
}

type Result struct {
	Success            bool
	ConfigRaw          string
	Warnings           []string
	Fingerprint, Error string
}

// Compile in an isolated work directory. Only the source (ciphertext for AGE)
// and user-owned overrides go on disk. The helper returns the result on stdout.
func (c Compiler) Compile(ctx context.Context, p profile.Profile, key string, preview, disable bool) (map[string]any, []string, error) {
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
	request := map[string]any{"profileUuid": p.ID, "profileDir": dir, "profilePath": path, "overrides": chain, "ageSecretKey": key, "skipRuntimePatches": true, "preview": preview}
	input, err := json.Marshal(request)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.Path, "raw")
	cmd.Stdin = bytes.NewReader(input)
	data, runErr := cmd.Output()
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	var result Result
	if json.Unmarshal(data, &result) != nil {
		if errors.Is(runErr, os.ErrNotExist) {
			return nil, nil, errors.New("找不到 Rust 配置编译器，请使用完整桌面安装包")
		}
		return nil, nil, errors.New("配置编译器未返回有效结果")
	}
	if !result.Success || runErr != nil {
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

// Never inherit management endpoints, listeners, system integration or arbitrary
// local paths from a subscription. Give HTTP providers a private, stable path.
func Prepare(config map[string]any, port int, controller, secret string, preview bool) error {
	for _, key := range []string{"port", "socks-port", "redir-port", "tproxy-port", "ss-config", "vmess-config", "tcptun-config", "udptun-config", "tuic-server", "listeners", "tunnels", "external-controller-tls", "external-controller-unix", "external-controller-pipe", "external-ui", "external-ui-url", "external-doh-server", "external-controller-cors", "tun", "ebpf", "iptables", "routing-mark", "interface-name", "geox-url", "global-client-fingerprint", "tls", "authentication", "hosts-file", "profile"} {
		delete(config, key)
	}
	config["allow-lan"] = false
	config["bind-address"] = "127.0.0.1"
	config["external-controller"] = controller
	config["secret"] = secret
	config["geo-auto-update"] = false
	config["tun"] = map[string]any{"enable": false}
	if preview {
		port = 0
	}
	config["mixed-port"] = port
	if dns, ok := config["dns"].(map[string]any); ok {
		delete(dns, "listen")
	}
	if ntp, ok := config["ntp"].(map[string]any); ok {
		ntp["enable"] = false
	}
	for _, field := range []string{"proxy-providers", "rule-providers"} {
		providers, _ := config[field].(map[string]any)
		for name, raw := range providers {
			provider, ok := raw.(map[string]any)
			if !ok {
				return fmt.Errorf("%s 格式无效", field)
			}
			if provider["type"] == "inline" {
				continue
			}
			if provider["type"] == "file" {
				path, _ := provider["path"].(string)
				if !filepath.IsLocal(path) {
					return errors.New("本地 Provider 路径必须位于配置目录中")
				}
				continue
			}
			source, _ := provider["url"].(string)
			hash := sha256.Sum256([]byte(field + "/" + name + "\x00" + source))
			provider["path"] = fmt.Sprintf("providers/%x", hash[:16])
		}
	}
	return nil
}
