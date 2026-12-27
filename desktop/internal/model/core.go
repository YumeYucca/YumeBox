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

package model

import (
	"encoding/json"
	"errors"
	"net"
	"runtime"
	"slices"
	"strconv"
	"syscall"
	"time"
)

type Phase string

const (
	IdlePhase     Phase = "已停止"
	StartingPhase Phase = "启动中"
	RunningPhase  Phase = "运行中"
	StoppingPhase Phase = "停止中"
	FailedPhase   Phase = "启动失败"
)

type State struct {
	Kernel               string
	Phase                Phase
	ProfileID            string
	Generation           uint64
	Started              time.Time
	Endpoint             string // private IPC endpoint, never the external HTTP controller
	Mode                 string
	Port                 int
	HTTPPort             int
	SOCKSPort            int
	MixedHost            string
	Managed              bool // owned by the privileged service
	SkipSelectionRestore bool
}

// The host proxy and the local HTTP probes use 127.0.0.1. A listener
// bound exclusively to another address cannot serve those requests.
func (s State) LocalProxyPort() int {
	return s.LocalProxyPorts().HTTP
}

func (s State) LocalProxyPorts() ProxyPorts {
	if s.MixedHost != "" && s.MixedHost != "127.0.0.1" {
		return ProxyPorts{}
	}
	if s.Port != 0 {
		return ProxyPorts{HTTP: s.Port, SOCKS: s.Port}
	}
	return ProxyPorts{HTTP: s.HTTPPort, SOCKS: s.SOCKSPort}
}

func (s State) MixedAddress() string {
	return s.ProxyAddress(s.Port)
}

func (s State) ProxyListenerPorts() []int {
	var ports []int
	for _, port := range []int{s.Port, s.HTTPPort, s.SOCKSPort} {
		if port > 0 && !slices.Contains(ports, port) {
			ports = append(ports, port)
		}
	}
	return ports
}

func (s State) ProxyAddress(port int) string {
	host := s.MixedHost
	if host == "" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

type Event struct {
	Time          time.Time
	Kind, Message string
}

type LogEntry struct {
	Time    time.Time
	Level   string
	Message string
}

type Inspection struct {
	Original, Final string
	Encrypted       bool
}

type ProviderReport struct{ Attempted, Failed, Cached int }

// LaunchSettings contains the fields a running core cannot reliably rebind
// through PUT /configs. It is read once, never sent to the service separately.
type LaunchSettings struct {
	Controller     string         `yaml:"external-controller"`
	ControllerTLS  string         `yaml:"external-controller-tls"`
	ControllerCORS any            `yaml:"external-controller-cors"`
	ControllerMark any            `yaml:"external-controller-routing-mark"`
	UI             string         `yaml:"external-ui"`
	UIURL          string         `yaml:"external-ui-url"`
	UIName         string         `yaml:"external-ui-name"`
	DoH            string         `yaml:"external-doh-server"`
	Secret         string         `yaml:"secret"`
	TLS            any            `yaml:"tls"`
	Tun            map[string]any `yaml:"tun"`
	AllowLAN       bool           `yaml:"allow-lan"`
	Bind           string         `yaml:"bind-address"`
	LogLevel       string         `yaml:"log-level"`
}

// CoreSpec is a compiled, validated kernel launch configuration.
type CoreSpec struct {
	Kernel     string
	Executable string
	Config     []byte         // exact input to both -t and -f -
	Launch     LaunchSettings `json:"-"`
	Home       string
	State      State
	Proxy      SystemProxySettings `json:"-"`
}

func AvailablePort(port int) (int, error) {
	socket, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return 0, err
	}
	defer socket.Close()
	return socket.Addr().(*net.TCPAddr).Port, nil
}

// PortLingers reports a port that nobody listens on but macOS still reserves for
// the root kernel that just closed it. Root can bind it at once, the desktop
// user only after 30 to 60 seconds.
func PortLingers(port int) bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	if _, err := AvailablePort(port); !errors.Is(err, syscall.EADDRINUSE) {
		return false
	}
	conn, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
	if err == nil {
		conn.Close()
	}
	return errors.Is(err, syscall.ECONNREFUSED)
}

// NextAvailablePort returns the first free loopback port after start.
func NextAvailablePort(start int) (int, error) {
	var last error
	for port := start + 1; port <= start+200 && port <= 65535; port++ {
		if _, err := AvailablePort(port); err == nil || PortLingers(port) {
			return port, nil
		} else {
			last = err
		}
	}
	if last == nil {
		last = errors.New("没有可用端口")
	}
	return 0, last
}

// The external listener belongs to the profile. Private IPC endpoints are
// launch arguments and never appear here.
func DisplayConfig(doc map[string]any) (string, error) {
	copy := make(map[string]any, len(doc))
	for k, v := range doc {
		switch k {
		case "secret", "authentication", "external-controller-unix", "external-controller-pipe":
			continue
		case "tls":
			if tls, ok := v.(map[string]any); ok {
				public := make(map[string]any)
				for field, value := range tls {
					if field != "private-key" && field != "ech-key" {
						public[field] = value
					}
				}
				v = public
			}
		}
		copy[k] = v
	}
	data, err := json.MarshalIndent(copy, "", "  ")
	return string(data), err
}
