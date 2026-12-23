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

//go:generate go tool addlicense -f scripts/license-header.tmpl main.go internal resources/assets.go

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
