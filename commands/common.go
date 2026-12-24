// Package commands implements the GO-BOX subcommands.
package commands

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/Stoufiler/go-box/api"
	"github.com/Tomy2e/livebox-api-client"
	"github.com/urfave/cli/v3"
)

const (
	flagIP          = "ip"
	flagPassword    = "password"
	flagInsecureTLS = "insecure-tls"
	flagDebug       = "debug"

	passwordEnvVar = "GOBOX_PASSWORD" // #nosec G101 -- name of a variable, not a credential
)

type boxAction func(ctx context.Context, client *livebox.Client, in io.Reader, out io.Writer) error

// Flags returns the flags shared by all the commands.
func Flags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:     flagIP,
			Usage:    "IP address of box (use https://<ip> if the box requires HTTPS)",
			Required: true,
		},
		&cli.StringFlag{
			Name: flagPassword,
			Usage: "Password of box. Other users of this computer can see it and it stays in the shell history: " +
				"prefer the interactive prompt or the environment variable",
			Sources:     cli.EnvVars(passwordEnvVar),
			HideDefault: true,
		},
		&cli.BoolFlag{
			Name:  flagInsecureTLS,
			Usage: "Accept the self-signed HTTPS certificate of the box",
		},
		&cli.BoolFlag{
			Name:  flagDebug,
			Usage: "Print the responses of the box without their private values, to report a bug",
		},
	}
}

func createBoxCommand(name, usage string, action boxAction) *cli.Command {
	return &cli.Command{
		Name:  name,
		Usage: usage,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			password := cmd.String(flagPassword)
			if password == "" {
				var err error
				if password, err = promptPassword(); err != nil {
					return err
				}
			}

			options := api.Options{
				Address:     cmd.String(flagIP),
				Password:    password,
				InsecureTLS: cmd.Bool(flagInsecureTLS),
			}
			if cmd.Bool(flagDebug) {
				options.Debug = os.Stderr
			}
			client, err := api.NewClient(options)
			if err != nil {
				return err
			}

			// The client only authenticates on the first request: send one before
			// claiming that the connection works.
			if err := api.CheckConnection(ctx, client); err != nil {
				return fmt.Errorf("could not connect to %s: %w", name, err)
			}

			// The model is only informative: ignore the boxes that do not send it.
			device, err := api.GetDeviceInfo(ctx, client)
			if err != nil {
				device = nil
			}
			api.DisplayConnection(os.Stdout, name, device)

			if err := action(ctx, client, os.Stdin, os.Stdout); err != nil {
				return fmt.Errorf("%s command failed: %w", name, err)
			}
			return nil
		},
	}
}
