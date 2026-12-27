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

package core

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/config"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/process"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

type localSupervisor struct{ *process.Manager }

func (localSupervisor) Prepare(context.Context, model.CoreSpec) error { return nil }

func testCore(t *testing.T) *Coordinator {
	t.Helper()
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to a directory containing mihomo-alpha")
	}
	root := t.TempDir()
	c := New(config.New(root, assets), localSupervisor{process.New(root)}, &fakeHost{}, fakeCatalog{}, root, assets)
	t.Cleanup(func() {
		_ = c.Stop()
		_ = c.log.file.Close()
	})
	return c
}

func TestControllerRotation(t *testing.T) {
	c := testCore(t)
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	settings := model.Defaults()
	settings.Network = model.CoreOnly
	start := func(addr, key string) State {
		p := model.Profile{ID: "11111111-1111-4111-8111-111111111111", Content: []byte(fmt.Sprintf(
			"external-controller: %s\nsecret: %s\nrules: ['MATCH,DIRECT']\n", addr, key))}
		state, err := c.Start(ctx, p, "", settings)
		if err != nil {
			t.Fatal(err)
		}
		client, err := controller.NewIPC(state.Endpoint)
		if err != nil || !client.Reachable(ctx) {
			t.Fatal("IPC unreachable after apply")
		}
		return state
	}
	address := func() string {
		port, err := model.AvailablePort(0)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("127.0.0.1:%d", port)
	}
	first := address()
	a := start(first, "first")
	if b := start(first, "first"); b.Endpoint != a.Endpoint {
		t.Fatal("unchanged controller restarted")
	}
	old, _ := controller.Open(first, "first")
	if !old.Reachable(ctx) {
		t.Fatal("first controller unreachable")
	}
	start(first, "second")
	current, _ := controller.Open(first, "second")
	if old.Reachable(ctx) || !current.Reachable(ctx) {
		t.Fatal("secret change not applied")
	}
	second := address()
	start(second, "second")
	moved, _ := controller.Open(second, "second")
	if current.Reachable(ctx) || !moved.Reachable(ctx) {
		t.Fatal("controller address change not applied")
	}
}
