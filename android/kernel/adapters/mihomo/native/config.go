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

package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/metacubex/mihomo/common/yaml"
	"github.com/metacubex/mihomo/component/age"
	"github.com/metacubex/mihomo/config"
)

func parseRuntimeConfig(opts options, data []byte) (*config.Config, []string, error) {
	raw, managedCreatesTun, err := unmarshalRuntimeConfig(opts, data)
	if err != nil {
		return nil, nil, err
	}
	requiredNames, err := validateTrafficMode(opts, raw)
	if err != nil {
		return nil, nil, err
	}
	cfg, err := config.ParseRawConfig(raw)
	if err != nil {
		return nil, nil, err
	}
	if opts.tunFd >= 0 {
		if err := configureTun(cfg, opts); err != nil {
			return nil, nil, fmt.Errorf("configure tun: %w", err)
		}
	} else if managedCreatesTun {
		cfg.General.Tun.NoGatewayDNSHijack = true
	}
	return cfg, requiredNames, nil
}

func unmarshalRuntimeConfig(opts options, data []byte) (*config.RawConfig, bool, error) {
	managed := opts.mode == "tun" && opts.hasManagedTun && !opts.configPassthrough
	if opts.tunFd < 0 && !managed {
		raw, err := config.UnmarshalRawConfig(data)
		return raw, false, err
	}

	raw := config.DefaultRawConfig()
	defaultHijack := raw.Tun.DNSHijack
	// Only a profile-owned active TUN may inherit the kernel's wildcard DNS hijack.
	raw.Tun.DNSHijack = nil
	if managed {
		// Managed options are defaults. The profile wins for stack, routes and DNS.
		if err := applyManagedTun(&raw.Tun, opts.managedTun); err != nil {
			return nil, false, err
		}
		raw.Tun.Enable = false
	}
	decoded, err := age.DecryptBytes(data)
	if err != nil {
		return nil, false, fmt.Errorf("decrypt config: %w", err)
	}
	if err := yaml.Unmarshal(decoded, raw); err != nil {
		return nil, false, err
	}
	if !managed {
		return raw, false, nil
	}

	managedCreatesTun := !raw.Tun.Enable
	if raw.Tun.Enable && raw.Tun.DNSHijack == nil {
		raw.Tun.DNSHijack = defaultHijack
	}
	raw.Tun.Enable = true
	return raw, managedCreatesTun, nil
}

func applyManagedTun(tun *config.RawTun, payload string) error {
	payload = strings.TrimSpace(payload)
	if !strings.HasPrefix(payload, "{") {
		return fmt.Errorf("--managed-tun requires a JSON object of Mihomo tun options")
	}
	// Shadow DNS fields so host options cannot enable interception.
	overlay := struct {
		*config.RawTun
		DNSHijack json.RawMessage `json:"dns-hijack"`
		DNSMode   json.RawMessage `json:"dns-mode"`
	}{RawTun: tun}
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&overlay); err != nil || decoder.InputOffset() != int64(len(payload)) {
		return fmt.Errorf("--managed-tun contains invalid Mihomo tun options")
	}
	if overlay.DNSHijack != nil || overlay.DNSMode != nil {
		return fmt.Errorf("--managed-tun cannot set DNS options; configure DNS in the profile")
	}
	return nil
}

func validateTrafficMode(opts options, raw *config.RawConfig) ([]string, error) {
	var names []string
	for _, inbound := range raw.Listeners {
		typ, _ := inbound["type"].(string)
		if typ == "ebpf" && opts.mode != "ebpf" {
			return nil, fmt.Errorf("an eBPF listener requires eBPF mode")
		}
		if typ == "tun" {
			switch {
			case opts.tunFd >= 0:
				return nil, fmt.Errorf("listeners: `type: tun` cannot be combined with the inherited TUN descriptor")
			case opts.mode == "ebpf":
				return nil, fmt.Errorf("eBPF mode cannot be combined with a named TUN listener")
			case opts.hasManagedTun && !opts.configPassthrough:
				return nil, fmt.Errorf("--managed-tun cannot enable a second TUN alongside a named TUN listener")
			}
		}
		if (opts.mode == "tun" && typ == "tun") || (opts.mode == "ebpf" && typ == "ebpf") {
			name := ""
			if value := inbound["name"]; value != nil {
				name = fmt.Sprint(value)
			}
			names = append(names, name)
		}
	}
	switch opts.mode {
	case "tun":
		if !raw.Tun.Enable && len(names) == 0 {
			return nil, fmt.Errorf("TUN mode requires tun.enable: true or a named `type: tun` listener")
		}
	case "ebpf":
		if raw.Tun.Enable {
			return nil, fmt.Errorf("eBPF mode cannot be combined with tun.enable: true")
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("eBPF mode requires a `type: ebpf` listener in the profile")
		}
	}
	return names, nil
}
