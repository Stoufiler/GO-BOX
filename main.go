package main

import (
	"fmt"
	"os"

	"github.com/Stoufiler/go-box/api"
	"github.com/Stoufiler/go-box/cli"
)

// version is set at build time by GoReleaser.
var version = ""

func main() {
	if err := cli.Run(os.Args, version); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", api.ErrorText(err))
		os.Exit(1)
	}
}
