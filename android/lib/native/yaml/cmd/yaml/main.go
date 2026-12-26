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
	convert := profileyaml.Parse
	if len(os.Args) == 2 && os.Args[1] == "marshal" {
		convert = profileyaml.Marshal
	}
	input, err := io.ReadAll(os.Stdin)
	if err == nil {
		var output []byte
		output, err = convert(input)
		if err == nil {
			_, err = os.Stdout.Write(output)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
