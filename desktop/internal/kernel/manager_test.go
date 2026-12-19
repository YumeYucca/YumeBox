// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import (
	"runtime"
	"strings"
	"testing"
)

func TestSignedIndex(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip()
	}
	builds, err := Catalog()
	if err != nil || len(builds) != 4 {
		t.Fatal(err)
	}
	if _, err := verify(append([]byte(" "), index...), signature); err == nil {
		t.Fatal("invalid signature accepted")
	}
	root := t.TempDir()
	for _, build := range builds {
		if DriverFor(build.ID) != build.Runtime {
			t.Fatal("unknown runtime")
		}
		build.ID = "../bad"
		if build.Install(t.Context(), root, strings.NewReader("invalid")) == nil || build.Remove(root) == nil || build.Installed(root) {
			t.Fatal("unsafe path accepted")
		}
	}
	if err := builds[0].Install(t.Context(), root, strings.NewReader("corrupt")); err == nil || builds[0].Installed(root) {
		t.Fatal("invalid artifact installed")
	}
	if _, err := Resolve(root, "", "../../another"); err == nil {
		t.Fatal("unlisted executable accepted")
	}
}
