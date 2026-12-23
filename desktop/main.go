// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"os"

	"github.com/YumeYucca/YumeBox/internal/infra/service"
	"github.com/YumeYucca/YumeBox/internal/ui"
	"github.com/egoist/mygo"
)

//go:embed mygo.json
var manifest []byte

func main() {
	if service.Dispatch(os.Args[1:]) {
		return
	}
	// Plain Go builds have no native bundle metadata.
	if mygo.App.Version() == "" {
		var info struct{ Version string }
		if err := json.Unmarshal(manifest, &info); err != nil {
			log.Fatal(err)
		}
		mygo.App.SetVersion(info.Version)
	}
	if err := ui.Launch(); err != nil {
		log.Fatal(err)
	}
}
