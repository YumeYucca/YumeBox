// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"io"
	"os"

	"github.com/YumeYucca/YumeBox/desktop/internal/override"
)

func read(path string, max int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > max {
		return nil, fmt.Errorf("YAML exceeds %d bytes", max)
	}
	return raw, nil
}

func run(args []string) error {
	if len(args) == 2 && args[0] == "--check" {
		return checkLibrary(args[1])
	}
	if len(args) != 2 && len(args) != 4 {
		return fmt.Errorf("usage: yumebox-override SOURCE PATCH [LIBRARY PROFILE]")
	}
	source, err := read(args[0], 8<<20)
	if err != nil {
		return err
	}
	patch, err := read(args[1], override.MaxSize)
	if err != nil && !(len(args) == 4 && os.IsNotExist(err)) {
		return err
	}
	raw, err := override.Apply(source, string(patch))
	if err == nil && len(args) == 4 {
		raw, err = applyLibrary(raw, args[2], args[3], "/usr/share/yumebox")
	}
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(raw)
	return err
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
