package commands

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Stoufiler/go-box/api"
	"github.com/Tomy2e/livebox-api-client"
	"github.com/urfave/cli/v3"
)

// LiveboxCommand returns the command that fetches the settings of a Livebox.
func LiveboxCommand() *cli.Command {
	return createBoxCommand("livebox", "Fetch infos from Livebox", liveboxAction)
}

func liveboxAction(ctx context.Context, client *livebox.Client, in io.Reader, out io.Writer) error {
	ont, err := getOptionalOnt(ctx, client)
	if err != nil {
		return err
	}

	mac, err := api.GetMacAddress(ctx, client)
	if err != nil {
		return err
	}

	vlan, err := api.GetInternetVlan(ctx, client)
	if err != nil {
		return err
	}

	dhcp, err := api.GetDHCPInfos(ctx, client)
	if err != nil {
		return err
	}

	displayGpon(in, out, ont)
	api.DisplayUDMInfos(out, vlan, mac, dhcp)
	return nil
}

// getOptionalOnt returns nil if the box has no built-in ONT, which is the case
// of the Livebox 4: the other settings are still useful.
func getOptionalOnt(ctx context.Context, client *livebox.Client) (*api.OntInfo, error) {
	ont, err := api.GetOntInfos(ctx, client)
	if errors.Is(err, api.ErrNoOnt) {
		return nil, nil
	}
	return ont, err
}

func displayGpon(in io.Reader, out io.Writer, ont *api.OntInfo) {
	if ont == nil {
		fmt.Fprintln(out, "\n⚠️  This box has no built-in ONT: the GPON commands cannot be generated")
		return
	}
	api.DisplayGponCommands(in, out, ont)
}
