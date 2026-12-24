package main

import (
	"context"
	"os"

	"github.com/Stoufiler/go-box/internal/cli"
	"github.com/Stoufiler/go-box/internal/display"
)

// version is set at build time by GoReleaser.
var version = ""

func main() {
	if err := cli.New(version).Run(context.Background(), os.Args); err != nil {
		display.Error(display.WithColors(os.Stderr), err)
		os.Exit(1)
	}
}
