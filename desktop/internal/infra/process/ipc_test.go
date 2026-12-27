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

package process_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/config"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/process"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestMihomoExplicitBind(t *testing.T) {
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to a directory containing mihomo-alpha")
	}
	// Reserve the same port on the default loopback. It must not prevent
	// another application from using an explicitly different local address.
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	raw := fmt.Sprintf("allow-lan: true\nbind-address: 127.0.0.2\nmixed-port: %d\nrules: ['MATCH,DIRECT']\n", port)
	root := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	spec, err := config.New(root, assets).Compile(ctx, model.Profile{
		ID: "11111111-1111-4111-8111-111111111111", Content: []byte(raw),
	}, "", model.Defaults(), nil)
	if err != nil {
		t.Fatal(err)
	}
	proc, err := process.New(root).Launch(ctx, spec, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Stop()
	if model.UsesSystemProxy(spec.State.Mode) {
		t.Fatal("system proxy would be pointed at an unrelated listener")
	}
	conn, err := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.2:%d", port), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

func TestMihomoIPC(t *testing.T) {
	t.Setenv("CLASH_OVERRIDE_SECRET", "ignored-env-secret")
	t.Setenv("CLASH_OVERRIDE_EXTERNAL_CONTROLLER", "127.0.0.1:0")
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to a directory containing mihomo-alpha")
	}
	for _, external := range []bool{false, true} {
		t.Run(fmt.Sprintf("external=%t", external), func(t *testing.T) {
			root := t.TempDir()
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			cfg := model.Defaults()
			cfg.Network = model.CoreOnly
			p := model.Profile{ID: "11111111-1111-4111-8111-111111111111", Content: []byte("# 原始配置\r\nmode: rule\r\nbase: &rules ['MATCH,DIRECT']\r\nrules: *rules\r\n")}
			var addr string
			if external {
				port, err := model.AvailablePort(0)
				if err != nil {
					t.Fatal(err)
				}
				addr = fmt.Sprintf("127.0.0.1:%d", port)
				p.Content = append(p.Content, []byte("external-controller: "+addr+"\nsecret: fixture\n")...)
			}
			spec, err := config.New(root, assets).Compile(ctx, p, "", cfg, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !kernel.ValidEndpoint(spec.State.Endpoint) || spec.State.Port != 0 {
				t.Fatal("invalid IPC-only state")
			}
			if !bytes.Equal(spec.Config, p.Content) {
				t.Fatal("launch changed the source YAML")
			}
			cmd := kernel.Command(ctx, spec.Executable, spec.Home, spec.Config, false)
			stdin, err := io.ReadAll(cmd.Stdin)
			if err != nil || !bytes.Equal(stdin, p.Content) {
				t.Fatal("kernel stdin differs from profile")
			}
			proc, err := process.New(root).Launch(ctx, spec, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer proc.Stop()
			local, err := controller.NewIPC(spec.State.Endpoint)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = local.Read(ctx); err != nil {
				t.Fatal(err)
			}
			raw := bytes.Replace(p.Content, []byte("mode: rule"), []byte("mode: direct"), 1)
			if err = proc.Reload(ctx, raw); err != nil {
				t.Fatal(err)
			}
			if snap, err := local.Read(ctx); err != nil || snap.Mode != "direct" {
				t.Fatalf("IPC reload failed: %v", err)
			}
			if err = proc.Reload(ctx, []byte("invalid: [")); err == nil {
				t.Fatal("invalid YAML was accepted")
			}
			if snap, err := local.Read(ctx); err != nil || snap.Mode != "direct" {
				t.Fatalf("failed reload did not restore the last good YAML: %v", err)
			}
			if external {
				noKey, _ := controller.Open(addr, "")
				withKey, _ := controller.Open(addr, "fixture")
				if noKey.Reachable(ctx) || !withKey.Reachable(ctx) {
					t.Fatal("external authentication did not follow the profile")
				}
			}
		})
	}
}
