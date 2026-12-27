// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package platform

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestWindowsProxySnapshot(t *testing.T) {
	if os.Getenv("YUMEBOX_TEST_HOST_PROXY") == "" {
		t.Skip("set YUMEBOX_TEST_HOST_PROXY to query the active Windows proxy configuration")
	}
	lease, err := systemLease(t.Context(), model.ProxyPorts{HTTP: 7890}, model.Defaults().Proxy, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("LAN and %d RAS entries selected for read-only verification", len(lease.Changes)-1)
	for _, target := range lease.Changes {
		snapshot, err := lease.read(t.Context(), target)
		if err != nil {
			t.Fatal(err)
		}
		if snapshot != missing && !json.Valid([]byte(snapshot)) {
			t.Fatal("WinINet returned an invalid proxy snapshot")
		}
	}
}
