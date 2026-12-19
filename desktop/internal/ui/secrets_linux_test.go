// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"testing"

	"github.com/egoist/mygo"
)

// Run only in the private session created by scripts/check-keyring.sh.
func TestIsolatedSecretService(t *testing.T) {
	if os.Getenv("YUME_TEST_KEYRING") != "private" {
		t.Skip("requires temporary keyring")
	}
	vault := mygo.Secrets.Service("com.github.yumeyucca.yumebox.desktop.integration")
	key := controllerKey("https://controller.invalid/" + rand.Text())
	value := []byte(rand.Text())
	if err := vault.Set(key, value); err != nil {
		t.Fatal(err)
	}
	defer vault.Delete(key)
	loaded, err := vault.Get(key)
	if err != nil || !bytes.Equal(value, loaded) {
		t.Fatalf("keyring read failed: %v", err)
	}
	if err := vault.Delete(key); err != nil {
		t.Fatal(err)
	}
	if val, err := vault.Get(key); !errors.Is(err, mygo.ErrSecretNotFound) || len(val) != 0 {
		t.Fatal("deleted key is still readable")
	}
}
