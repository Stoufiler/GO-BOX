package cli

import (
	"context"
	"runtime"
	"slices"
	"strings"

	"github.com/Stoufiler/go-box/internal/box"
	"github.com/Stoufiler/go-box/internal/display"
	"github.com/urfave/cli/v3"
)

// reportIssue tries everything that GO-BOX can do and displays the results, for
// the users who open an issue.
func reportIssue(ctx context.Context, cmd *cli.Command) error {
	options, err := connectionOptions(cmd)
	if err != nil {
		return err
	}

	report := display.IssueReport{
		Version:     cmd.Root().Version,
		System:      runtime.GOOS + "/" + runtime.GOARCH,
		Address:     describeAddress(options.Address),
		Command:     cmd.Name,
		InsecureTLS: options.InsecureTLS,
	}
	options.Record = func(exchange box.Exchange) {
		// Several settings come from the same answer.
		if !slices.Contains(report.Exchanges, exchange) {
			report.Exchanges = append(report.Exchanges, exchange)
		}
	}
	addResult := func(name string, err error) {
		result := "OK"
		if err != nil {
			result = box.PublicError(err, options)
		}
		report.Results = append(report.Results, display.Result{Name: name, Text: result})
	}

	client, err := box.Connect(ctx, options)
	addResult("Connection", err)
	if err == nil {
		report.Device, err = client.Device(ctx)
		addResult("Model", err)
		_, err = client.ONT(ctx)
		addResult("Fiber modem (ONT)", err)
		_, err = client.LiveboxWAN(ctx)
		addResult("Livebox settings", err)
		_, err = client.FunboxWAN(ctx)
		addResult("Funbox settings", err)
	}

	display.Issue(cmd.Root().Writer, display.WithColors(cmd.Root().ErrWriter), report)
	return nil
}

// describeAddress only tells if the address is the default one.
func describeAddress(address string) string {
	address = strings.TrimSuffix(strings.TrimSpace(address), "/")
	protocol := "HTTP"
	if host, isHTTPS := strings.CutPrefix(address, "https://"); isHTTPS {
		address, protocol = host, "HTTPS"
	}
	if strings.TrimPrefix(address, "http://") == box.DefaultAddress {
		return protocol + ", default address"
	}
	return protocol + ", other address"
}
