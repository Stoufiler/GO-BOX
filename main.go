package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Stoufiler/go-box/internal/cli"
	"github.com/Stoufiler/go-box/internal/safetext"
)

// version is set at build time by GoReleaser.
var version = ""

func main() {
	if err := cli.New(version).Run(context.Background(), os.Args); err != nil {
		// The error may contain a text sent by the box.
		fmt.Fprintln(os.Stderr, "\n❌ "+safetext.Clean(err.Error()))
		os.Exit(1)
	}
}
