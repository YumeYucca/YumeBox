// SPDX-License-Identifier: AGPL-3.0-only

package model

import (
	"encoding/json"
	"net"
	"strconv"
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
	Kernel           string
	Phase            Phase
	Preview          bool
	ProfileID        string
	Generation       uint64
	Started          time.Time
	Endpoint, Secret string
	Mode             string
	Port             int
}

type Event struct {
	Time          time.Time
	Kind, Message string
}

type LogEntry struct {
	Level   string
	Message string
}

type Inspection struct {
	Original, Overridden, Final string
	Warnings                    []string
	Encrypted                   bool
}

type ProviderReport struct{ Attempted, Failed, Cached int }

// CoreSpec is a compiled, validated kernel launch configuration.
type CoreSpec struct {
	Kernel     string
	Executable string
	Config     []byte
	Home       string
	State      State
	Tunnel     TunnelSettings
}

func AvailablePort(port int) (int, error) {
	socket, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return 0, err
	}
	defer socket.Close()
	return socket.Addr().(*net.TCPAddr).Port, nil
}

// DisplayConfig renders a configuration document without controller
// credentials or per-launch endpoints.
func DisplayConfig(doc map[string]any) (string, error) {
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
