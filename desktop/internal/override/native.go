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
	decoder := yaml.NewDecoder(strings.NewReader(patch))
	var doc yaml.Node
	if err := decoder.Decode(&doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return ErrInvalid
	}
	if decoder.Decode(&doc) != io.EOF {
		return ErrInvalid
	}
	return nil
}

// ApplyNative passes the profile and selected override to the packaged
// compiler in memory. The caller validates the result with its actual core.
func ApplyNative(ctx context.Context, assets string, source []byte, patch string, encrypted bool) ([]byte, error) {
	if strings.TrimSpace(patch) == "" {
		return source, nil
	}
	if err := ValidateNativePatch(patch); err != nil {
		return nil, err
	}
	if !utf8.Valid(source) || !utf8.ValidString(patch) {
		return nil, errors.New("配置与覆写必须使用 UTF-8 编码")
	}
	type item struct {
		Ext     string `json:"ext"`
		Content string `json:"content"`
	}
	request, err := json.Marshal(struct {
		Source    string `json:"source"`
		Overrides []item `json:"overrides"`
	}{Source: string(source), Overrides: []item{{Ext: "yaml", Content: patch}}})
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
	cmd := exec.CommandContext(ctx, executable, "apply")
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
	if !encrypted && errors.As(err, &failure) {
		if details := strings.TrimSpace(string(failure.Stderr)); details != "" {
			return nil, fmt.Errorf("覆写执行失败 · %s", details)
		}
	}
	if !encrypted {
		return nil, fmt.Errorf("覆写执行失败 · %w", err)
	}
	return nil, errors.New("覆写执行失败，请检查配置和覆写")
}
