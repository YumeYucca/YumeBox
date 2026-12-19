// SPDX-License-Identifier: AGPL-3.0-only
package override

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	AccessAll    = "允许全部"
	AccessOnly   = "仅选中应用"
	AccessExcept = "排除选中应用"
)

// Access control is a routing policy inside the local TUN core. It cannot
// prevent a process from reaching the device, and requires process attribution.
func AccessRules(mode, list string) ([]string, error) {
	if mode == "" || mode == AccessAll {
		return nil, nil
	}
	if mode != AccessOnly && mode != AccessExcept {
		return nil, errors.New("访问控制模式无效")
	}
	var entries []string
	seen := map[string]bool{}
	for line := range strings.SplitSeq(list, "\n") {
		value := strings.TrimSpace(line)
		if value == "" || seen[value] {
			continue
		}
		if strings.ContainsAny(value, ",()\r\n\x00") || len(value) > 4096 {
			return nil, errors.New("进程名或路径含非法字符或过长")
		}
		kind := "PROCESS-NAME"
		if filepath.IsAbs(value) {
			kind = "PROCESS-PATH"
		} else if strings.ContainsAny(value, "/\\") {
			return nil, errors.New("请使用完整可执行文件路径或进程名")
		}
		if len(entries) >= 256 {
			return nil, errors.New("应用名单最多 256 项")
		}
		seen[value] = true
		entries = append(entries, kind+","+value)
	}
	if len(entries) == 0 {
		return nil, errors.New("请先添加应用路径或进程名")
	}
	if mode == AccessExcept {
		for i, item := range entries {
			entries[i] = item + ",DIRECT"
		}
		return entries, nil
	}
	// Negate membership once. Matched processes fall through to the user's
	// existing ordered rules and proxy groups. Unknown processes go direct.
	if len(entries) == 1 {
		return []string{fmt.Sprintf("NOT,((%s)),DIRECT", entries[0])}, nil
	}
	return []string{"NOT,((OR,((" + strings.Join(entries, "),(") + ")))),DIRECT"}, nil
}
func ApplyAccess(cfg map[string]any, mode, list string) error {
	rules, err := AccessRules(mode, list)
	if err != nil || len(rules) == 0 {
		return err
	}
	current, ok := cfg["rules"].([]any)
	if !ok || len(current) == 0 {
		return errors.New("访问控制需要含有 rules 的规则模式配置")
	}
	if value, _ := cfg["mode"].(string); value != "" && !strings.EqualFold(value, "rule") {
		return errors.New("访问控制仅适用于规则模式，请调整配置或禁用应用名单")
	}
	next := make([]any, 0, len(rules)+len(current))
	for _, rule := range rules {
		next = append(next, rule)
	}
	cfg["mode"] = "rule"
	cfg["find-process-mode"] = "always"
	cfg["rules"] = append(next, current...)
	return nil
}
