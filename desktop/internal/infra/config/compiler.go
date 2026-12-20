// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/YumeYucca/YumeBox/internal/infra/geo"
	"github.com/YumeYucca/YumeBox/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/override"
	"github.com/YumeYucca/YumeBox/internal/profile"
	"github.com/google/uuid"
)

// Compiler translates a profile and settings into a validated kernel launch
// specification. It also owns config inspection and provider prefetching.
type Compiler struct {
	Root, Assets string
	Compiler     override.Compiler

	mu                 sync.Mutex
	controller, secret string
}

func New(root, assets string) *Compiler {
	return &Compiler{Root: root, Assets: assets, Compiler: override.Compiler{Root: root, Path: override.LibraryPath(assets)}}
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
	if err := os.MkdirAll(filepath.Join(dir, "providers"), 0700); err != nil {
		return "", err
	}
	manager := geo.Manager{Root: c.Root, Assets: c.Assets}
	return dir, manager.Stage(dir)
}

func (c *Compiler) Compile(ctx context.Context, p profile.Profile, key string, settings model.Settings, preview bool, inspection *model.Inspection) (model.CoreSpec, error) {
	branch := settings.Kernel
	if branch == "" {
		branch = model.KernelAlpha
	}
	if branch != model.KernelAlpha && branch != model.KernelMeta {
		return model.CoreSpec{}, errors.New("不支持所选内核")
	}
	if settings.Network != model.System && settings.Network != model.CoreOnly && settings.Network != model.Tun {
		return model.CoreSpec{}, errors.New("当前平台缺少所选网络模式的支持")
	}
	if settings.Port < 1 || settings.Port > 65535 {
		return model.CoreSpec{}, errors.New("混合端口超出范围")
	}
	home, err := c.prepareHome(p.ID)
	if err != nil {
		return model.CoreSpec{}, err
	}
	endpoint, secret, err := c.localController()
	if err != nil {
		return model.CoreSpec{}, err
	}
	runtimeOverride, err := buildRuntimeOverride(settings, endpoint, secret, preview)
	if err != nil {
		return model.CoreSpec{}, err
	}
	runMode := "vpn"
	if settings.Network == model.Tun {
		runMode = "tun"
	}
	cfg, warnings, err := c.Compiler.Compile(ctx, p, key, home, runMode, settings.DisableOverrides, runtimeOverride)
	if err != nil {
		return model.CoreSpec{}, err
	}
	if inspection != nil && !p.Encrypted() {
		inspection.Warnings = warnings
		inspection.Overridden, err = model.DisplayConfig(cfg)
		if err != nil {
			return model.CoreSpec{}, err
		}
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
		return model.CoreSpec{}, errors.New("内核校验失败，请检查节点、规则与 Provider")
	}
	state := model.State{
		Kernel: branch, Phase: model.StartingPhase, ProfileID: p.ID, Preview: preview,
		Endpoint: endpoint, Secret: secret, Port: settings.Port, Mode: settings.Network,
	}
	return model.CoreSpec{
		Kernel: branch, Executable: executable, Config: raw, Home: home, State: state, Tunnel: settings.Tunnel,
	}, nil
}

func (c *Compiler) Inspect(ctx context.Context, p profile.Profile, key string, cfg model.Settings) (model.Inspection, error) {
	var view model.Inspection
	spec, err := c.Compile(ctx, p, key, cfg, false, &view)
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
	if err != nil {
		return model.Inspection{}, err
	}
	// Parse the original independently of overrides. A script may fix a source
	// that would fail kernel validation on its own, so only test the final config.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	original, err := c.Compiler.YAMLToJSON(ctx, p.Content)
	if ctx.Err() != nil {
		return model.Inspection{}, ctx.Err()
	}
	if err != nil {
		return model.Inspection{}, errors.New("无法解析原始配置以比较差异")
	}
	view.Original, err = model.DisplayConfig(original)
	return view, err
}
