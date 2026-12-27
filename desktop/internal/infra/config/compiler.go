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
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	"github.com/YumeYucca/YumeBox/desktop/internal/profile"
	"github.com/metacubex/age"
	"github.com/metacubex/age/armor"
	"go.yaml.in/yaml/v3"
)

// Compiler translates a profile and settings into a validated kernel launch
// specification. It also owns config inspection and provider prefetching.
type Compiler struct {
	Root, Assets   string
	OverrideAssets string
}

func New(root, assets string) *Compiler {
	return &Compiler{Root: root, Assets: assets, OverrideAssets: assets}
}

func decodeSource(p profile.Profile, key string) ([]byte, error) {
	if !p.Encrypted() {
		return p.Content, nil
	}
	secretKeys := strings.TrimSpace(key)
	if secretKeys == "" {
		return nil, errors.New("AGE 加密配置需要 AGE 密钥")
	}
	var identities []age.Identity
	for index, rawLine := range strings.Split(secretKeys, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "AGE-SECRET-KEY-PQ-1") {
			return nil, errors.New("暂不支持混合 AGE 密钥")
		}
		identity, err := age.ParseX25519Identity(line)
		if err != nil {
			return nil, fmt.Errorf("AGE 密钥第 %d 行无效", index+1)
		}
		identities = append(identities, identity)
	}
	if len(identities) == 0 {
		return nil, errors.New("请输入 AGE 密钥")
	}
	var source io.Reader = bytes.NewReader(p.Content)
	if bytes.HasPrefix(p.Content, []byte("-----BEGIN AGE ENCRYPTED FILE-----")) {
		source = armor.NewReader(bytes.NewReader(p.Content))
	}
	plaintext, err := age.Decrypt(source, identities...)
	if err != nil {
		return nil, errors.New("AGE 解密失败，请检查密钥")
	}
	return profile.Read(plaintext)
}

func normalizeYAML(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[key] = normalizeYAML(item)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			text, ok := key.(string)
			if !ok {
				text = fmt.Sprint(key)
			}
			out[text] = normalizeYAML(item)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = normalizeYAML(item)
		}
		return out
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return nil
		}
		return typed
	default:
		return value
	}
}

func parseProfileYAML(raw []byte, encrypted bool) (map[string]any, error) {
	var parsed map[string]any
	if err := yaml.Unmarshal(raw, &parsed); err != nil {
		if encrypted {
			return nil, errors.New("无法解析配置 YAML")
		}
		return nil, fmt.Errorf("无法解析配置 YAML · %w", err)
	}
	if parsed == nil {
		return nil, errors.New("无法解析配置 YAML")
	}
	return normalizeYAML(parsed).(map[string]any), nil
}

func (c *Compiler) Compile(ctx context.Context, p profile.Profile, key string, settings model.Settings, inspection *model.Inspection) (model.CoreSpec, error) {
	if !model.ValidNetwork(settings.Network) {
		return model.CoreSpec{}, errors.New("当前平台缺少所选网络模式的支持")
	}
	if err := ctx.Err(); err != nil {
		return model.CoreSpec{}, err
	}
	if p.ID == "" && len(p.Content) == 0 && settings.Network == model.CoreOnly {
		// Standby has no profile listeners and ignores saved overrides.
		p.Content = []byte("mode: direct\n")
		settings.Overrides = model.Overrides{}
		settings.DefaultOverride = ""
	} else if !validProfileID(p.ID) {
		return model.CoreSpec{}, errors.New("配置 ID 无效")
	}
	source, err := decodeSource(p, key)
	if err != nil {
		return model.CoreSpec{}, err
	}
	chain, err := override.Resolve(c.OverrideAssets, p.ID, settings)
	if err != nil {
		return model.CoreSpec{}, err
	}
	overlaid, err := override.ApplyNative(ctx, c.OverrideAssets, source, chain, p.Encrypted())
	if err != nil {
		return model.CoreSpec{}, err
	}
	raw, fields, err := compileDocument(overlaid, settings, p.Encrypted())
	if err != nil {
		return model.CoreSpec{}, err
	}
	if inspection != nil && !p.Encrypted() {
		inspection.Original, err = displayYAML(source)
		if err != nil {
			return model.CoreSpec{}, err
		}
		inspection.Final = inspection.Original
		if !bytes.Equal(source, raw) {
			inspection.Final, err = displayYAML(raw)
			if err != nil {
				return model.CoreSpec{}, err
			}
		}
	}
	cfg := fields.values()
	if err = ValidateRuntime(cfg); err != nil {
		return model.CoreSpec{}, err
	}
	port, tun, err := RuntimeNetwork(cfg)
	if err != nil {
		return model.CoreSpec{}, err
	}
	home := ProfileHome(c.Root, p.ID)
	if err = prepareHome(c.Root, home); err != nil {
		return model.CoreSpec{}, err
	}
	if err = stageProviders(home, p, cfg); err != nil {
		return model.CoreSpec{}, err
	}
	testCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	branch := settings.Kernel
	if !model.ValidKernel(branch) {
		branch = model.KernelAlpha
	}
	executable, err := (kernel.Manager{}).Executable(c.Root, c.Assets, branch)
	if err != nil {
		return model.CoreSpec{}, err
	}
	if err = kernel.Validate(testCtx, executable, home, raw); err != nil {
		if testCtx.Err() != nil {
			return model.CoreSpec{}, testCtx.Err()
		}
		if errors.Is(err, os.ErrNotExist) {
			return model.CoreSpec{}, errors.New("找不到所选内核程序")
		}
		if !p.Encrypted() {
			if detail := strings.TrimSpace(err.Error()); detail != "" {
				return model.CoreSpec{}, fmt.Errorf("内核校验失败 · %s", detail)
			}
		}
		return model.CoreSpec{}, errors.New("内核校验失败，请检查节点、规则与 Provider")
	}
	state := model.State{
		SkipSelectionRestore: fields.Profile.StoreSelected != nil && !*fields.Profile.StoreSelected,
		Kernel:               branch, Phase: model.StartingPhase, ProfileID: p.ID,
		Endpoint: kernel.Endpoint(), Port: port, MixedHost: MixedHost(cfg),
		HTTPPort: fields.HTTPPort, SOCKSPort: fields.SOCKSPort,
	}
	state.Mode = model.NetworkMode(state.LocalProxyPorts().Supports(settings.Proxy.Mode) && model.UsesSystemProxy(settings.Network), tun)
	return model.CoreSpec{
		Kernel: branch, Executable: executable, Config: raw, Home: home, State: state,
		Proxy: settings.Proxy, Launch: fields.Launch,
	}, nil
}

func (c *Compiler) Inspect(ctx context.Context, p profile.Profile, key string, cfg model.Settings) (model.Inspection, error) {
	var view model.Inspection
	_, err := c.Compile(ctx, p, key, cfg, &view)
	if err != nil {
		return model.Inspection{}, err
	}
	if p.Encrypted() {
		return model.Inspection{Encrypted: true}, nil
	}
	return view, nil
}

func displayYAML(raw []byte) (string, error) {
	doc, err := parseProfileYAML(raw, false)
	if err != nil {
		return "", err
	}
	return model.DisplayConfig(doc)
}
