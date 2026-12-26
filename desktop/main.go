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

package main

//go:generate go tool addlicense -f ../scripts/desktop/license-header.tmpl main.go internal resources/assets.go

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/service"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/store"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
	"github.com/YumeYucca/YumeBox/desktop/internal/ui"
	"github.com/egoist/mygo"
)

//go:embed mygo.json
var manifest []byte

// Only the native entry point opens SQLite, after acquiring the instance lock.
func openStore() (ports.Store, error) {
	root, err := store.Directory()
	if err != nil {
		return nil, err
	}
	return store.Open(root)
}

func main() {
	if service.Dispatch(os.Args[1:]) {
		return
	}
	var info struct {
		VersionName string
		VersionCode int
	}
	if err := json.Unmarshal(manifest, &info); err != nil {
		log.Fatal(err)
	}
	mygo.App.SetVersion(fmt.Sprintf("%s (%d)", info.VersionName, info.VersionCode))
	if err := ui.Launch(openStore); err != nil {
		log.Fatal(err)
	}
}
