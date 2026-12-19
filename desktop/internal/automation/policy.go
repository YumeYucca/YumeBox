// SPDX-License-Identifier: AGPL-3.0-only
package automation

import (
	"errors"
	"github.com/google/uuid"
	"strings"
)

type Action string

const (
	Keep  Action = "Keep"
	Start Action = "Start"
	Stop  Action = "Stop"
)

type Rule struct {
	SSID    string `json:"ssid"`
	Action  Action `json:"action"`
	Profile string `json:"profileUuid,omitempty"`
}

// Android v1 stores exact, case-sensitive SSIDs. Empty SSID denotes disconnection.
type Policy struct {
	Enabled        bool   `json:"wifiAutomationEnabled"`
	Rules          []Rule `json:"wifiAutomationRules"`
	Other          Action `json:"wifiAutomationOtherWifiAction"`
	Offline        Action `json:"wifiAutomationNoWifiAction"`
	OtherProfile   string `json:"wifiAutomationOtherWifiProfileUuid"`
	OfflineProfile string `json:"wifiAutomationNoWifiProfileUuid"`
}

func (p Policy) Match(ssid string) Rule {
	if !p.Enabled {
		return Rule{Action: Keep}
	}
	if ssid == "" {
		return Rule{Action: p.Offline, Profile: p.OfflineProfile}
	}
	for _, r := range p.Rules {
		if ssid == r.SSID {
			return r
		}
	}
	return Rule{Action: p.Other, Profile: p.OtherProfile}
}
func (p *Policy) Validate() error {
	if p.Other == "" {
		p.Other = Keep
	}
	if p.Offline == "" {
		p.Offline = Keep
	}
	valid := func(action Action, profile string) bool {
		return (action == Start || action == Stop || action == Keep) && (profile == "" || uuid.Validate(profile) == nil)
	}
	if !valid(p.Other, p.OtherProfile) || !valid(p.Offline, p.OfflineProfile) || len(p.Rules) > 512 {
		return errors.New("Wi-Fi 默认操作或规则数量无效")
	}
	seen := map[string]bool{}
	for _, r := range p.Rules {
		if r.SSID == "" || strings.ContainsAny(r.SSID, "\r\n\x00") || seen[r.SSID] || r.Action == Keep || !valid(r.Action, r.Profile) {
			return errors.New("Wi-Fi 规则无效或名称重复")
		}
		seen[r.SSID] = true
	}
	return nil
}
