// SPDX-License-Identifier: AGPL-3.0-only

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
	if !UsesTun(mode) {
		return mode
	}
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
	IPv6  bool
	MTU   int
	Stack string
}

const (
	DefaultSidebarWidth float32 = 200
	MinSidebarWidth     float32 = 200
	MaxSidebarWidth     float32 = 440
)

const (
	DefaultFontSize = 14
	MinFontSize     = 10
	MaxFontSize     = 22
)

type Backend struct{ ID, Name, Endpoint string }

type Settings struct {
	Kernel string
	Tunnel TunnelSettings
	Appearance
	Collapsed       bool
	SidebarWidth    float32
	Order, Layout   string
	LogLevel        string
	EventFilter     string
	HideExit        bool
	RuleTab         int
	ConnectionTab   int
	LogTab          int
	ConnectionSort  int
	ConnectionDesc  bool
	Network         string
	RoutingMode     string
	Port            int
	UserAgent       string
	Theme           string
	Material        string
	Accent          string
	Font            string
	FontWeight      int
	FontSize        int
	Tray            bool
	OpenAtLogin     bool
	AutoStart       bool
	Schema          int
	Notify, Restart bool
	UpdateOnStart   bool
}

func Defaults() Settings {
	return Settings{
		Tunnel:         TunnelSettings{MTU: 1500, Stack: "gvisor"},
		Appearance:     Appearance{Language: "System"},
		Order:          "原始顺序",
		Layout:         "卡片",
		LogLevel:       "全部",
		EventFilter:    "全部",
		HideExit:       true,
		ConnectionSort: -1,
		ConnectionDesc: true,
		Network:        CoreOnly,
		Port:           7890,
		Kernel:         KernelAlpha,
		Theme:          "跟随系统",
		Material:       "none",
		Accent:         "#006DE0",
		FontWeight:     400,
		FontSize:       DefaultFontSize,
		Tray:           true,
		AutoStart:      true,
		SidebarWidth:   DefaultSidebarWidth,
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
	if s.Material != "system" {
		s.Material = "none"
	}
	switch s.RoutingMode {
	case "rule", "global", "direct":
	default:
		s.RoutingMode = "" // Follow the profile until the first explicit selection.
	}
	s.Kernel = NormalizeKernel(s.Kernel)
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
	if s.Port < 1 || s.Port > 65535 {
		s.Port = 7890
	}
	s.normalizeTunnel()
}

func (s *Settings) normalizeTunnel() {
	t := &s.Tunnel
	if t.MTU < 1280 || t.MTU > 9000 {
		t.MTU = 1500
	}
	if t.Stack != "gvisor" && t.Stack != "mixed" && t.Stack != "system" {
		t.Stack = "gvisor"
	}
}
