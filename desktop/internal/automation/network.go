// SPDX-License-Identifier: AGPL-3.0-only
package automation

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Monitor emits an event only after repeated observations of the same network.
// A manual action suppresses the currently pending event until the next change.
type Monitor struct {
	network     string
	observation time.Time
	applied     bool
	manual      bool
}

func (m *Monitor) Manual() {
	m.manual = m.observation.IsZero()
	m.applied = true
}
func (m *Monitor) Observe(now time.Time, ssid string) bool {
	if m.observation.IsZero() || ssid != m.network {
		m.network = ssid
		m.observation = now
		m.applied = m.manual
		m.manual = false
		return false
	}
	if m.applied || now.Sub(m.observation) < 1500*time.Millisecond {
		return false
	}
	m.applied = true
	return true
}
func Available() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	_, err := exec.LookPath("nmcli")
	return err == nil
}

var unknown = errors.New("无法确定当前 Wi-Fi，保持运行状态")

// Only query active connections. A transient state or ambiguous set of active
// adapters must never be interpreted as a disconnect.
func activeID(raw string) (string, error) {
	id := ""
	for line := range strings.SplitSeq(raw, "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) != 3 {
			return "", unknown
		}
		if fields[0] != "802-11-wireless" && fields[0] != "wifi" {
			continue
		}
		if id != "" || fields[1] != "activated" || uuid.Validate(fields[2]) != nil {
			return "", unknown
		}
		id = fields[2]
	}
	return id, nil
}
func Current(ctx context.Context) (string, error) {
	query := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "nmcli", args...)
		cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
		out, err := cmd.Output()
		if err != nil {
			return "", unknown
		}
		return strings.TrimSuffix(string(out), "\n"), nil
	}
	raw, err := query("-t", "-f", "TYPE,STATE,UUID", "connection", "show", "--active")
	if err != nil {
		return "", err
	}
	id, err := activeID(raw)
	if err != nil || id == "" {
		return "", err
	}
	ssid, err := query("--escape", "no", "-g", "802-11-wireless.ssid", "connection", "show", "uuid", id)
	if err != nil || ssid == "" || strings.ContainsAny(ssid, "\r\n") {
		return "", unknown
	}
	return ssid, nil
}
