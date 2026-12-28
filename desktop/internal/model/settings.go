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

// Package model holds the pure domain types and rules. It depends only on the
// standard library; persistence, OS integration and UI live in other layers.
package model

const (
	System    = "系统代理"
	CoreOnly  = "仅运行内核"
	Tun       = "TUN（实验）"
	SystemTun = "系统代理 + TUN"
)

func ValidNetwork(mode string) bool {
	return mode == CoreOnly || mode == System || mode == Tun || mode == SystemTun
}

func UsesTun(mode string) bool         { return mode == Tun || mode == SystemTun }
func UsesSystemProxy(mode string) bool { return mode == System || mode == SystemTun }

func WithoutTun(mode string) string {
	return NetworkMode(UsesSystemProxy(mode), false)
}

func NetworkMode(system, tun bool) string {
	switch {
	case system && tun:
		return SystemTun
	case system:
		return System
	case tun:
		return Tun
	default:
		return CoreOnly
	}
}

type Appearance struct {
	Language string
}

type TunnelSettings struct {
	IPv6                bool
	MTU                 int
	Stack               string
	Device              string
	AutoRoute           bool
	AutoRedirect        bool
	AutoDetectInterface bool
	StrictRoute         bool
	DNSHijack           string
	RouteExclude        string
}

const (
	DefaultSidebarWidth float32 = 200
	MinSidebarWidth     float32 = 200
	MaxSidebarWidth     float32 = 440
)

const (
	DefaultFont     = "OPPO Sans 4.0"
	DefaultFontSize = 14
	MinFontSize     = 10
	MaxFontSize     = 22
)

// Zero values inherit the profile. A stored value (including an old
// installation's defaults) is not consent to override the corresponding key.
type Overrides struct {
	Port, LAN, Tun, Tunnel, Mode bool
}

type Settings struct {
	Overrides       Overrides
	DefaultOverride string
	OverrideLibrary *OverrideLibrary
	Tunnel          TunnelSettings
	Proxy           SystemProxySettings
	Appearance
	ControllerAddress string
	ControllerSecret  string
	ControllerEnabled bool
	Collapsed         bool
	SidebarWidth      float32
	Order, Layout     string
	LogLevel          string
	ShowLogs          bool
	EventFilter       string
	HideExit          bool
	RuleTab           int
	ConnectionTab     int
	LogTab            int
	ConnectionSort    int
	ConnectionDesc    bool
	Network           string
	Kernel            string
	RoutingMode       string
	Port              int
	AllowLAN          bool
	Theme             string
	Material          string
	Accent            string
	Font              string
	FontWeight        int
	FontSize          int
	Tray              bool
	OpenAtLogin       bool
	SilentStart       bool
	AutoCheckUpdate   bool
	UpdateChannel     string
	AutoStart         bool
	Schema            int
	Notify, Restart   bool
}

func Defaults() Settings {
	return Settings{
		Tunnel:            TunnelSettings{Stack: "mips", AutoRoute: true, AutoDetectInterface: true},
		Proxy:             SystemProxySettings{Mode: "manual", Host: "127.0.0.1"},
		Appearance:        Appearance{Language: "System"},
		ControllerAddress: "http://127.0.0.1:9090",
		ControllerSecret:  "",
		ControllerEnabled: false,
		Order:             "原始顺序",
		Layout:            "卡片",
		LogLevel:          "全部",
		EventFilter:       "全部",
		HideExit:          true,
		ConnectionSort:    -1,
		ConnectionDesc:    true,
		Network:           System,
		Kernel:            KernelAlpha,
		Port:              7890,
		Theme:             "跟随系统",
		Material:          "none",
		Accent:            "#006DE0",
		Font:              DefaultFont,
		FontWeight:        400,
		FontSize:          DefaultFontSize,
		Tray:              true,
		AutoStart:         true,
		AutoCheckUpdate:   true,
		SidebarWidth:      DefaultSidebarWidth,
	}
}

// Normalize migrates persisted values written by older versions.
func (s *Settings) Normalize() {
	// Launching on open was never wired before schema 1, so the persisted
	// default (false) did not reflect a user decision.
	if s.Schema < 1 {
		s.AutoStart = true
		s.Schema = 1
	}
	if s.Schema < 2 {
		s.ControllerEnabled = false
		s.Schema = 2
	}
	if s.Schema < 3 {
		// Empty used to be the default. After migration it explicitly selects the system font.
		if s.Font == "" {
			s.Font = DefaultFont
		}
		s.Schema = 3
	}
	if s.ControllerAddress == "" {
		s.ControllerSecret = ""
		s.ControllerEnabled = false
	}
	if s.Proxy.Mode == "" {
		s.Proxy = Defaults().Proxy
	}
	if s.Material != "system" {
		s.Material = "none"
	}
	switch s.RoutingMode {
	case "rule", "global", "direct":
	default:
		s.RoutingMode = "" // Follow the profile until the first explicit selection.
	}
	if s.FontWeight < 100 || s.FontWeight > 900 {
		s.FontWeight = 400
	}
	if s.FontSize < MinFontSize || s.FontSize > MaxFontSize {
		s.FontSize = DefaultFontSize
	}
	if s.SidebarWidth == 0 || s.SidebarWidth == 268 {
		s.SidebarWidth = DefaultSidebarWidth
	}
	s.SidebarWidth = min(max(s.SidebarWidth, MinSidebarWidth), MaxSidebarWidth)
	if s.Network == "TUN · IPv4（实验）" {
		s.Network = Tun
	}
	if !ValidNetwork(s.Network) {
		s.Network = CoreOnly
	}
	if !ValidKernel(s.Kernel) {
		s.Kernel = KernelAlpha
	}
	if s.Port < 1 || s.Port > 65535 {
		s.Port = 7890
	}
	s.normalizeTunnel()
}

func (s *Settings) normalizeTunnel() {
	t := &s.Tunnel
	if t.MTU != 0 && (t.MTU < 1280 || t.MTU > 9000) {
		t.MTU = 0
	}
	if !t.validStack() {
		t.Stack = Defaults().Tunnel.Stack
	}
}
