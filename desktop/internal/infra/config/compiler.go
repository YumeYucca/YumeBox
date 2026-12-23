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
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/internal/infra/geo"
	"github.com/YumeYucca/YumeBox/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"
	"github.com/google/uuid"
	"github.com/metacubex/age"
	"github.com/metacubex/age/armor"
	"go.yaml.in/yaml/v3"
)

// Compiler translates a profile and settings into a validated kernel launch
// specification. It also owns config inspection and provider prefetching.
type Compiler struct {
	Root, Assets string

	mu                 sync.Mutex
	controller, secret string
}

func New(root, assets string) *Compiler {
	return &Compiler{Root: root, Assets: assets}
}

func token() string { b := make([]byte, 32); rand.Read(b); return hex.EncodeToString(b) }

func (c *Compiler) localController() (string, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.controller == "" {
		endpoint, err := kernel.Endpoint()
		if err != nil {
			return "", "", err
		}
		c.controller, c.secret = endpoint, token()
	}
	return c.controller, c.secret, nil
}

func (c *Compiler) prepareHome(id string) (string, error) {
	if uuid.Validate(id) != nil {
		return "", errors.New("配置 ID 无效")
	}
	dir := filepath.Join(c.Root, "imported", id)
	if err := os.MkdirAll(filepath.Join(dir, "providers"), 0o700); err != nil {
		return "", err
	}
	manager := geo.Manager{Root: c.Root, Assets: c.Assets}
	return dir, manager.Stage(dir)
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
	default:
		return value
	}
}

func parseProfileYAML(raw []byte) (map[string]any, error) {
	var parsed map[string]any
	if err := yaml.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		return nil, errors.New("无法解析配置 YAML")
	}
	return normalizeYAML(parsed).(map[string]any), nil
}

func (c *Compiler) Compile(ctx context.Context, p profile.Profile, key string, settings model.Settings, inspection *model.Inspection) (model.CoreSpec, error) {
	if !model.ValidNetwork(settings.Network) {
		return model.CoreSpec{}, errors.New("当前平台缺少所选网络模式的支持")
	}
	if settings.Port < 1 || settings.Port > 65535 {
		return model.CoreSpec{}, errors.New("混合端口超出范围")
	}
	if err := ctx.Err(); err != nil {
		return model.CoreSpec{}, err
	}
	var home string
	var err error
	if p.ID == "" && len(p.Content) == 0 && settings.Network == model.CoreOnly {
		home = filepath.Join(c.Root, "standby")
		err = os.MkdirAll(home, 0o700)
		p.Content = []byte("mode: direct\n")
		settings.RoutingMode = ""
	} else {
		home, err = c.prepareHome(p.ID)
	}
	if err != nil {
		return model.CoreSpec{}, err
	}
	endpoint, secret, err := c.localController()
	if err != nil {
		return model.CoreSpec{}, err
	}
	source, err := decodeSource(p, key)
	if err != nil {
		return model.CoreSpec{}, err
	}
	cfg, err := parseProfileYAML(source)
	if err != nil {
		return model.CoreSpec{}, err
	}
	if inspection != nil && !p.Encrypted() {
		inspection.Original, err = model.DisplayConfig(cfg)
		if err != nil {
			return model.CoreSpec{}, err
		}
	}
	if err = PrepareConfig(cfg, settings, endpoint, secret); err != nil {
		return model.CoreSpec{}, err
	}
	if err = stageProviders(home, p, cfg); err != nil {
		return model.CoreSpec{}, err
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return model.CoreSpec{}, err
	}
	testCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	executable, err := (kernel.Manager{}).Executable(c.Assets)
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
		return model.CoreSpec{}, errors.New("内核校验失败，请检查节点、规则与 Provider")
	}
	state := model.State{
		Kernel: model.KernelAlpha, Phase: model.StartingPhase, ProfileID: p.ID,
		Endpoint: endpoint, Secret: secret, Port: settings.Port, Mode: settings.Network,
	}
	return model.CoreSpec{
		Kernel: model.KernelAlpha, Executable: executable, Config: raw, Home: home, State: state,
		Tunnel: settings.Tunnel, Proxy: settings.Proxy,
	}, nil
}

func (c *Compiler) Inspect(ctx context.Context, p profile.Profile, key string, cfg model.Settings) (model.Inspection, error) {
	var view model.Inspection
	spec, err := c.Compile(ctx, p, key, cfg, &view)
	if err != nil {
		return model.Inspection{}, err
	}
	if p.Encrypted() {
		return model.Inspection{Encrypted: true}, nil
	}
	var final map[string]any
	if err = json.Unmarshal(spec.Config, &final); err != nil {
		return model.Inspection{}, err
	}
	view.Final, err = model.DisplayConfig(final)
	return view, err
}
