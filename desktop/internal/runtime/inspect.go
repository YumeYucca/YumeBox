// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
)

type Inspection struct {
	Original, Overridden, Final string
	Warnings                    []string
	Encrypted                   bool
}

// Use the same JSON representation on both sides. Controller credentials and
// per-launch endpoints are never part of an editor document.
func displayConfig(doc map[string]any) (string, error) {
	copy := make(map[string]any, len(doc))
	for k, v := range doc {
		switch k {
		case "secret", "external-controller", "external-controller-tls", "external-controller-unix", "external-controller-pipe":
			continue
		}
		copy[k] = v
	}
	data, err := json.MarshalIndent(copy, "", "  ")
	return string(data), err
}
func (r *Coordinator) Inspect(ctx context.Context, p profile.Profile, key string, cfg storage.Settings) (Inspection, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var view Inspection
	proc, err := r.compile(ctx, p, key, cfg, false, &view)
	if err != nil {
		return Inspection{}, err
	}
	if p.Encrypted() {
		return Inspection{Encrypted: true}, nil
	}
	var final map[string]any
	if err = json.Unmarshal(proc.config, &final); err != nil {
		return Inspection{}, err
	}
	view.Final, err = displayConfig(final)
	if err != nil {
		return Inspection{}, err
	}
	// Parse the original independently of overrides. A script may fix a source
	// that would fail kernel validation on its own, so only test the final config.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.Compiler.Path, "helper", "yaml-parse")
	cmd.Stdin = bytes.NewReader(p.Content)
	raw, err := cmd.Output()
	if ctx.Err() != nil {
		return Inspection{}, ctx.Err()
	}
	var original map[string]any
	if err != nil || json.Unmarshal(raw, &original) != nil {
		return Inspection{}, errors.New("无法解析原始配置以比较差异")
	}
	view.Original, err = displayConfig(original)
	return view, err
}
