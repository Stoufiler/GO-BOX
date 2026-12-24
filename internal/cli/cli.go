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
	"github.com/Stoufiler/go-box/internal/stick"
	"github.com/urfave/cli/v3"
)

const (
	flagIP          = "ip"
	flagPassword    = "password"
	flagInsecureTLS = "insecure-tls"
	flagDebug       = "debug"
	flagStickIP     = "stick-ip"

	passwordVariable = "GOBOX_PASSWORD" // #nosec G101 -- name of a variable, not a credential
)

const description = `Connect this computer to your box, then run one of these commands:

   GO-BOX livebox
   GO-BOX funbox

GO-BOX asks for the password of the administration page of the box. It only reads
the settings of the box, it never changes them. It can also configure a LEOX GPON
stick, and asks before each change.

Once the fiber is in the stick, check if Orange accepts it:

   GO-BOX stick`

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
			&cli.StringFlag{
				Name:  flagStickIP,
				Usage: "address of the GPON stick",
				Value: stick.DefaultAddress,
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
			stickCommand(),
		},
		// Used when there is no command, or when it does not exist.
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if name := cmd.Args().First(); name != "" {
				return fmt.Errorf("the command %q does not exist: use livebox, funbox or stick", name)
			}
			if cmd.Bool(flagDebug) {
				return reportIssue(ctx, cmd)
			}
			return cli.ShowRootCommandHelp(cmd)
		},
	}
}

// wanDisplay displays the Internet settings of a box.
type wanDisplay struct {
	router func(out io.Writer, step int)
	// ipv6 is nil if there is nothing to add for IPv6.
	ipv6 func(out io.Writer, step int)
}

// wanReader reads the Internet settings of a box.
type wanReader func(ctx context.Context, client *box.Client) (wanDisplay, error)

func readLivebox(ctx context.Context, client *box.Client) (wanDisplay, error) {
	wan, err := client.LiveboxWAN(ctx)
	return wanDisplay{
		router: func(out io.Writer, step int) { display.LiveboxWAN(out, step, wan) },
		ipv6:   func(out io.Writer, step int) { display.LiveboxIPv6(out, step, wan) },
	}, err
}

func readFunbox(ctx context.Context, client *box.Client) (wanDisplay, error) {
	wan, err := client.FunboxWAN(ctx)
	return wanDisplay{router: func(out io.Writer, step int) { display.FunboxWAN(out, step, wan) }}, err
}

func boxCommand(name, usage string, readWAN wanReader) *cli.Command {
	return &cli.Command{
		Name:  name,
		Usage: usage,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Bool(flagDebug) {
				return reportIssue(ctx, cmd)
			}

			out := display.WithColors(cmd.Root().Writer)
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
			wan, err := readWAN(ctx, client)
			if err != nil {
				return suggestIssue(err)
			}

			display.Connected(out, device)
			nextStep := 0
			user := user{in: bufio.NewReader(cmd.Root().Reader), out: out}
			if ontErr != nil {
				display.NoONT(out)
			} else {
				nextStep = install(ctx, &installation{user: user, address: cmd.String(flagStickIP), ont: ont, displayRouter: wan.router})
			}
			if nextStep == 0 {
				wan.router(out, 3)
				nextStep = 4
			}
			if wan.ipv6 != nil {
				wan.ipv6(out, nextStep)
			}
			display.Conclusion(out)
			return nil
		},
	}
}

// install configures the stick, or prints the commands if the user prefers them or
// if GO-BOX cannot do it. It returns 0 if the settings of the router are still to
// be displayed.
func install(ctx context.Context, i *installation) (nextStep int) {
	display.StickQuestion(i.out)
	if i.accepts() {
		nextStep, err := i.run(ctx)
		if err == nil {
			return nextStep
		}
		if !errors.Is(err, errDeclined) {
			display.StickFailed(i.out, err)
		}
	}
	display.ONTCommands(i.out, i.ont)
	display.OLTQuestion(i.out)
	vendorID, _ := i.answer()
	display.OLTCommands(i.out, strings.ToUpper(vendorID), i.ont)
	return 0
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
