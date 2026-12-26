//go:build !android

// The development CLI and host tests use the same parser without requiring a host C toolchain.
package main

import (
	"fmt"
	"io"
	"os"

	"yumebox/profileyaml"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "expected one YAML operation")
		os.Exit(1)
	}
	input, err := io.ReadAll(os.Stdin)
	if err == nil {
		var output []byte
		output, err = profileyaml.Convert(input, os.Args[1])
		if err == nil {
			_, err = os.Stdout.Write(output)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
