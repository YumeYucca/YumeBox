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

// Package service implements the privileged kernel helper used by YumeBox.
// The GUI talks to a local system service over an authenticated IPC channel;
// the service launches, reloads and stops Mihomo with administrator/root
// privileges, which TUN mode requires.
package service

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

const (
	// maxMessage bounds one IPC payload; profiles are at most 32 MiB.
	maxMessage = 64 << 20

	protocolVersion = 3
	cmdPing         = "ping"
	cmdStatus       = "status"
	cmdLaunch       = "launch-v3"
	cmdReload       = "reload"
	cmdStop         = "stop"
)

// ErrUnavailable reports that the service IPC endpoint is absent or refused
// the connection, meaning no privileged service is running for this user.
var ErrUnavailable = errors.New("内核服务未运行")

// A background kernel retry must respect the user's authorization decision.
var (
	ErrElevationCanceled = errors.New("已取消管理员授权")
	ErrElevationDenied   = errors.New("管理员授权被拒绝")
)

type request struct {
	Started time.Time       `json:"started,omitzero"`
	Token   string          `json:"token"`
	Command string          `json:"command"`
	Spec    *model.CoreSpec `json:"spec,omitempty"`
	Config  []byte          `json:"config,omitempty"`
}

type response struct {
	Bundle   string       `json:"bundle,omitempty"`
	Protocol int          `json:"protocol,omitempty"`
	OK       bool         `json:"ok"`
	Error    string       `json:"error,omitempty"`
	State    *model.State `json:"state,omitempty"`
}

// installConfig is the root-only service configuration written by the
// elevated installer. The GUI keeps the same token in its user data directory
// (mode 0600) and presents it on every RPC.
type installConfig struct {
	Bundle   string  `json:"bundle"`
	Token    string  `json:"token"`
	UserRoot string  `json:"userRoot"`
	UserUID  *uint32 `json:"userUid,omitempty"`
}

func readMessage(r io.Reader, out any) error {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return err
	}
	size := binary.BigEndian.Uint32(header[:])
	if size == 0 || size > maxMessage {
		return errors.New("IPC 消息长度无效")
	}
	data, err := io.ReadAll(io.LimitReader(r, int64(size)))
	if err != nil {
		return err
	}
	if uint64(len(data)) != uint64(size) {
		return io.ErrUnexpectedEOF
	}
	return json.Unmarshal(data, out)
}

func writeMessage(w io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(data) == 0 || len(data) > maxMessage {
		return errors.New("IPC 消息长度无效")
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(data)))
	if _, err := w.Write(header[:]); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// TokenPath returns the user-owned file holding the service authentication
// token. The elevated installer copies this value into the system service
// configuration; the GUI never stores it elsewhere.
func TokenPath(userRoot string) string {
	return filepath.Join(userRoot, "service.token")
}

func ensureToken(userRoot string) (string, error) {
	if token, err := readToken(userRoot); err == nil {
		return token, nil
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	if err := os.MkdirAll(userRoot, 0o700); err != nil {
		return "", err
	}
	if err := writeFileAtomic(TokenPath(userRoot), []byte(token+"\n"), 0o600); err != nil {
		return "", err
	}
	return token, nil
}

func readToken(userRoot string) (string, error) {
	data, err := os.ReadFile(TokenPath(userRoot))
	if err != nil {
		return "", errors.Join(ErrUnavailable, err)
	}
	token := strings.TrimSpace(string(data))
	if len(token) < 32 {
		return "", errors.Join(ErrUnavailable, errors.New("服务令牌无效"))
	}
	return token, nil
}

func loadInstallConfig() (installConfig, error) {
	var cfg installConfig
	data, err := os.ReadFile(serviceConfigPath())
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, errors.New("内核服务配置损坏")
	}
	if len(cfg.Token) < 32 || !filepath.IsAbs(cfg.UserRoot) {
		return cfg, errors.New("内核服务配置缺少有效令牌")
	}
	return cfg, nil
}

func writeInstallConfig(cfg installConfig) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	dir := filepath.Dir(serviceConfigPath())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := writeFileAtomic(serviceConfigPath(), data, 0o600); err != nil {
		return err
	}
	return secureSystemFile(serviceConfigPath())
}

func removeInstallConfig() error {
	err := os.Remove(serviceConfigPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, ".yumebox-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if err := temp.Chmod(perm); err != nil && !errors.Is(err, os.ErrPermission) {
		_ = temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func authorize(want, got string) bool {
	if len(want) == 0 || len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(want), []byte(got)) == 1
}

// Supported reports whether this platform can host the kernel service.
func Supported() bool {
	return supportedPlatform()
}

// ServiceName returns the human-readable platform service identifier.
func ServiceName() string {
	return platformServiceName()
}

// ConfigPath exposes the root-only service configuration path for diagnostics.
func ConfigPath() string {
	return serviceConfigPath()
}

// SocketPath exposes the IPC endpoint path for diagnostics.
func SocketPath() string {
	return socketPath()
}

// dispatchArgs parses the service-only command line before the UI starts.
func dispatchArgs(args []string) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}
	switch args[0] {
	case "--service":
		if err := runService(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1, true
		}
		return 0, true
	case "--elevate":
		return handleElevate(args[1:]), true
	default:
		return 0, false
	}
}

// Dispatch handles --service and --elevate before the UI opens. It returns
// true when the process was a service or elevation helper.
func Dispatch(args []string) bool {
	code, handled := dispatchArgs(args)
	if handled {
		os.Exit(code)
	}
	return false
}
