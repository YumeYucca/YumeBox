// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package override

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// ValidateNativePatch checks the editor's document boundary. The shared
// compiler handles semantic decoding, including Mihomo's ordered DNS maps.
func ValidateNativePatch(patch string) error {
	if len(patch) > MaxSize {
		return ErrInvalid
	}
	if strings.TrimSpace(patch) == "" {
		return nil
	}
	if err := validateYAML(patch); err != nil {
		return ErrInvalid
	}
	return nil
}

var errSingleMapping = errors.New("覆写必须是单个 YAML 映射")

func validateYAML(patch string) error {
	decoder := yaml.NewDecoder(strings.NewReader(patch))
	var doc yaml.Node
	if err := decoder.Decode(&doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return errSingleMapping
	}
	if decoder.Decode(&doc) != io.EOF {
		return errSingleMapping
	}
	return nil
}

type Input struct {
	Ext     string `json:"ext"`
	Content string `json:"content"`
}

type nativeRequest struct {
	Source    string  `json:"source,omitempty"`
	Overrides []Input `json:"overrides"`
	Sensitive bool    `json:"sensitive,omitempty"`
}

// CheckNative parses overrides with the packaged compiler without running JS.
func CheckNative(ctx context.Context, assets string, chain []Input) error {
	_, err := invokeNative(ctx, assets, "check", nativeRequest{Overrides: chain})
	return err
}

// ApplyNative passes the profile and selected override to the packaged
// compiler in memory. The caller validates the result with its actual core.
func ApplyNative(ctx context.Context, assets string, source []byte, chain []Input, encrypted bool) ([]byte, error) {
	if len(chain) == 0 {
		return source, nil
	}
	if !utf8.Valid(source) {
		return nil, errors.New("配置与覆写必须使用 UTF-8 编码")
	}
	return invokeNative(ctx, assets, "apply", nativeRequest{Source: string(source), Overrides: chain, Sensitive: encrypted})
}

func invokeNative(ctx context.Context, assets, command string, payload nativeRequest) ([]byte, error) {
	request, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	binary := "override"
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	executable, err := filepath.Abs(filepath.Join(assets, binary))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, command)
	hideConsole(cmd)
	cmd.Stdin = bytes.NewReader(request)
	result, err := cmd.Output()
	if err == nil {
		return result, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var failure *exec.ExitError
	if !payload.Sensitive && errors.As(err, &failure) {
		if details := strings.TrimSpace(string(failure.Stderr)); details != "" {
			return nil, fmt.Errorf("覆写执行失败 · %s", details)
		}
	}
	if !payload.Sensitive {
		return nil, fmt.Errorf("覆写执行失败 · %w", err)
	}
	return nil, errors.New("覆写执行失败，请检查配置和覆写")
}
