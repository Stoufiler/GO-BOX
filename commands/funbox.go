package commands

import (
	"context"
	"io"

	"github.com/Stoufiler/go-box/api"
	"github.com/Tomy2e/livebox-api-client"
	"github.com/urfave/cli/v3"
)

// FunboxCommand returns the command that fetches the settings of a Funbox.
func FunboxCommand() *cli.Command {
	return createBoxCommand("funbox", "Fetch infos from Funbox", funboxAction)
}

func funboxAction(ctx context.Context, client *livebox.Client, in io.Reader, out io.Writer) error {
	ppp, err := api.GetPPPInfos(ctx, client)
	if err != nil {
		return err
	}

	vlan, err := api.GetInternetVlan(ctx, client)
	if err != nil {
		return err
	}

	ont, err := getOptionalOnt(ctx, client)
	if err != nil {
		return err
	}

	api.DisplayFunboxInfos(out, vlan, ppp)
	displayGpon(in, out, ont)
	return nil
}
