// SPDX-License-Identifier: AGPL-3.0-only

// Package model holds the pure domain types and rules. It depends only on the
// standard library; persistence, OS integration and UI live in other layers.
package model

const (
	System   = "系统代理"
	CoreOnly = "仅运行内核"
	Tun      = "TUN（实验）"
)

type Appearance struct {
	Language                                               string
	Blur, Noise, Brightness, Contrast, Saturation, Clarity float64
	Blend                                                  string
	Classic, Still, NoLens                                 bool
}

var Blends = []string{"None", "InfoThin", "InfoRegular", "ColoredThin", "ColoredRegular", "ColoredThick", "PuredRegular", "PuredThick", "OverlayThin", "OverlayThick"}

func MoeDefaults() Appearance {
	return Appearance{Language: "System", Blur: 48, Noise: 0.0035, Brightness: -0.3, Contrast: 0.9, Saturation: 1.15, Clarity: 0.45, Blend: "ColoredThick"}
}

type TunnelSettings struct {
	Name         string
	IPv6, DNS    bool
	MTU          int
	Stack        string
	AutoRoute    bool
	StrictRoute  bool
	AutoRedirect bool
	DNSMode      string
	FakeIPRange  string
	FakeIPRange6 string
}

const (
	DefaultSidebarWidth float32 = 268
	MinSidebarWidth     float32 = 200
	MaxSidebarWidth     float32 = 440
)

type Settings struct {
	Kernel string
	Tunnel TunnelSettings
	Appearance
	Collapsed        bool
	SidebarWidth     float32
	Order, Layout    string
	Network          string
	Port             int
	UserAgent        string
	Theme            string
	Accent           string
	LightTheme       string
	DarkTheme        string
	Font             string
	Quote            string
	Author           string
	Flat             bool
	Tray             bool
	AutoStart        bool
	Notify, Restart  bool
	UpdateOnStart    bool
	DisableOverrides bool
}

func Defaults() Settings {
	return Settings{
		Tunnel: TunnelSettings{
			Name: "Yume", MTU: 1500, Stack: "gvisor",
			AutoRoute: true, AutoRedirect: true,
			DNSMode: "redir-host", FakeIPRange: "198.18.0.1/16", FakeIPRange6: "fc00::/18",
		},
		Appearance: MoeDefaults(), Order: "原始顺序", Layout: "卡片", Network: System, Port: 7890, Theme: "跟随系统", Accent: "#007339", LightTheme: "cursor-light", DarkTheme: "winc-night", Quote: "その指で染めてください", Author: "秽翼的尤斯蒂娅", Kernel: KernelAlpha, Tray: true, SidebarWidth: DefaultSidebarWidth,
	}
}

// Normalize migrates persisted values written by older versions.
func (s *Settings) Normalize() {
	s.Kernel = NormalizeKernel(s.Kernel)
	if s.LightTheme == "" {
		s.LightTheme = "cursor-light"
	}
	if s.DarkTheme == "" {
		s.DarkTheme = "winc-night"
	}
	if s.SidebarWidth == 0 {
		s.SidebarWidth = DefaultSidebarWidth
	}
	s.SidebarWidth = min(max(s.SidebarWidth, MinSidebarWidth), MaxSidebarWidth)
	if s.Network == "TUN · IPv4（实验）" {
		s.Network = Tun
	}
	s.normalizeTunnel()
}

func (s *Settings) normalizeTunnel() {
	t := &s.Tunnel
	legacy := t.Name == "" && t.DNSMode == ""
	if t.MTU == 0 {
		t.MTU = 1500
	}
	if t.Stack == "" {
		t.Stack = "gvisor"
	}
	if legacy {
		t.AutoRoute, t.AutoRedirect = true, true
	}
	if t.DNSMode == "" {
		t.DNSMode = "redir-host"
	}
	if t.FakeIPRange == "" {
		t.FakeIPRange = "198.18.0.1/16"
	}
	if t.FakeIPRange6 == "" {
		t.FakeIPRange6 = "fc00::/18"
	}
	if t.Name == "" {
		t.Name = "Yume"
	}
}
