// Package cli defines the command line interface of GO-BOX.
package cli

import (
	"context"
	"runtime/debug"

	"github.com/Stoufiler/go-box/commands"
	"github.com/urfave/cli/v3"
)

// Run parses the arguments and executes the requested command.
func Run(args []string, version string) error {
	return newApp(version).Run(context.Background(), args)
}

func newApp(version string) *cli.Command {
	return &cli.Command{
		Name:    "GO-BOX",
		Usage:   "CLI tool to fetch infos from Livebox/Funbox",
		Version: resolveVersion(version),
		Flags:   commands.Flags(),
		Commands: []*cli.Command{
			commands.LiveboxCommand(),
			commands.FunboxCommand(),
		},
	}
}

// resolveVersion falls back to the version recorded by the Go toolchain when
// the binary was not built by GoReleaser.
func resolveVersion(version string) string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}
