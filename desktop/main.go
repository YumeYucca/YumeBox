// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"log"
	"os"

	"github.com/YumeYucca/YumeBox/internal/infra/service"
	"github.com/YumeYucca/YumeBox/internal/ui"
)

func main() {
	if service.Dispatch(os.Args[1:]) {
		return
	}
	if err := ui.Launch(); err != nil {
		log.Fatal(err)
	}
}
