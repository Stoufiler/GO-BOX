// Package cli defines the commands of GO-BOX.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"strings"

	"github.com/Stoufiler/go-box/internal/box"
	"github.com/Stoufiler/go-box/internal/display"
	"github.com/urfave/cli/v3"
)

const (
	flagIP          = "ip"
	flagPassword    = "password"
	flagInsecureTLS = "insecure-tls"
	flagDebug       = "debug"

	passwordVariable = "GOBOX_PASSWORD" // #nosec G101 -- name of a variable, not a credential
)

const description = `Connect this computer to your box, then run one of these commands:

   GO-BOX livebox
   GO-BOX funbox

GO-BOX asks for the password of the administration page of the box. It only reads
the settings of the box, it never changes them.`

// New returns the command line application.
func New(version string) *cli.Command {
	return &cli.Command{
		Name:        "GO-BOX",
		Usage:       "get the settings to replace your Livebox or your Funbox",
		Description: description,
		Version:     resolveVersion(version),
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  flagIP,
				Usage: "address of the box, with https:// if it requires HTTPS",
				Value: box.DefaultAddress,
			},
			&cli.StringFlag{
				Name:        flagPassword,
				Usage:       "password of the box; not recommended, because it stays in the history of the terminal",
				Sources:     cli.EnvVars(passwordVariable),
				HideDefault: true,
			},
			&cli.BoolFlag{
				Name:  flagInsecureTLS,
				Usage: "accept the certificate of the box, even if it is unknown",
			},
			&cli.BoolFlag{
				Name:    flagDebug,
				Aliases: []string{"issue"},
				Usage:   "GO-BOX does not work? display a report without your personal data, to send in an issue",
			},
		},
		Commands: []*cli.Command{
			boxCommand("livebox", "display the settings of a Livebox (Orange France)", readLivebox),
			boxCommand("funbox", "display the settings of a Funbox (Orange Poland)", readFunbox),
		},
		// Used when there is no command, or when it does not exist.
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if name := cmd.Args().First(); name != "" {
				return fmt.Errorf("the command %q does not exist: use livebox or funbox", name)
			}
			if cmd.Bool(flagDebug) {
				return reportIssue(ctx, cmd)
			}
			return cli.ShowRootCommandHelp(cmd)
		},
	}
}

// wanReader reads the Internet settings of a box and returns a function that
// displays them.
type wanReader func(ctx context.Context, client *box.Client) (func(out io.Writer), error)

func readLivebox(ctx context.Context, client *box.Client) (func(out io.Writer), error) {
	wan, err := client.LiveboxWAN(ctx)
	return func(out io.Writer) { display.LiveboxWAN(out, wan) }, err
}

func readFunbox(ctx context.Context, client *box.Client) (func(out io.Writer), error) {
	wan, err := client.FunboxWAN(ctx)
	return func(out io.Writer) { display.FunboxWAN(out, wan) }, err
}

func boxCommand(name, usage string, readWAN wanReader) *cli.Command {
	return &cli.Command{
		Name:  name,
		Usage: usage,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Bool(flagDebug) {
				return reportIssue(ctx, cmd)
			}

			in, out := cmd.Root().Reader, display.WithColors(cmd.Root().Writer)
			options, err := connectionOptions(cmd)
			if err != nil {
				return err
			}
			client, err := box.Connect(ctx, options)
			if err != nil {
				return fmt.Errorf("could not connect to the box: %w", err)
			}

			// Read everything before displaying the instructions: the user
			// unplugs the box while following them.
			device, err := client.Device(ctx)
			if err != nil {
				device = box.Device{} // It is only informative.
			}
			ont, ontErr := client.ONT(ctx)
			if ontErr != nil && !errors.Is(ontErr, box.ErrNoONT) {
				return suggestIssue(ontErr)
			}
			displayWAN, err := readWAN(ctx, client)
			if err != nil {
				return suggestIssue(err)
			}

			display.Connected(out, device)
			if ontErr != nil {
				display.NoONT(out)
			} else {
				display.ONTCommands(out, ont)
				display.OLTQuestion(out)
				display.OLTCommands(out, readOLTVendorID(in), ont)
			}
			displayWAN(out)
			return nil
		},
	}
}

// suggestIssue is for the errors that the user cannot fix.
func suggestIssue(err error) error {
	return fmt.Errorf("%w. Get help with GO-BOX --debug", err)
}

// connectionOptions returns the options given by the user. It asks for the
// password if it is missing.
func connectionOptions(cmd *cli.Command) (box.Options, error) {
	errOut := display.WithColors(cmd.Root().ErrWriter)
	options := box.Options{
		Address:     cmd.String(flagIP),
		Password:    cmd.String(flagPassword),
		InsecureTLS: cmd.Bool(flagInsecureTLS),
	}
	if options.Password == "" {
		password, err := askPassword(errOut, options.Address)
		if err != nil {
			return box.Options{}, err
		}
		options.Password = password
	}
	display.Reading(errOut)
	return options, nil
}

// readOLTVendorID reads the answer of the user. It is empty if there is none.
func readOLTVendorID(in io.Reader) string {
	answer, _ := bufio.NewReader(in).ReadString('\n')
	return strings.ToUpper(strings.TrimSpace(answer))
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
