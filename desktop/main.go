// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"log"

	"github.com/YumeYucca/YumeBox-Desktop/internal/ui"
)

func main() {
	if err := ui.Launch(); err != nil {
		log.Fatal(err)
	}
}
