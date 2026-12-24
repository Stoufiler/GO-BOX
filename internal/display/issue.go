package display

import (
	"fmt"
	"io"
	"strings"

	"github.com/Stoufiler/go-box/internal/box"
	"github.com/Stoufiler/go-box/internal/safetext"
)

const newIssueURL = "https://github.com/Stoufiler/GO-BOX/issues/new?template=bug_report.yml"

// IssueReport contains what the developers need to fix a bug. It must not
// contain private values.
type IssueReport struct {
	Version     string
	System      string
	Command     string
	Address     string
	InsecureTLS bool
	Device      box.Device
	Results     []Result
	Exchanges   []box.Exchange
}

// Result tells if a step works.
type Result struct{ Name, Text string }

// Issue prints a report on out, and explains on help what to do with it.
func Issue(out, help io.Writer, report IssueReport) {
	line := strings.Repeat("-", 72)

	fmt.Fprintf(help, "\n%s between the two lines and paste it in a new issue:\n", paint(help, styleStrong, "Copy everything"))
	fmt.Fprintln(help, paint(help, styleLink, newIssueURL))
	fmt.Fprintln(help, "\n"+line)

	setting(out, "GO-BOX", report.Version+" ("+report.System+")")
	setting(out, "Command", report.Command)
	setting(out, "Address", report.Address)
	setting(out, "Insecure TLS", fmt.Sprint(report.InsecureTLS))
	setting(out, "Box", report.Device.Model)
	setting(out, "Firmware", report.Device.Firmware)
	fmt.Fprintln(out, "\nResults:")
	for _, result := range report.Results {
		setting(out, result.Name, result.Text)
	}
	fmt.Fprintln(out, "\nAnswers of the box:")
	for _, exchange := range report.Exchanges {
		fmt.Fprintln(out, "> "+safetext.Clean(exchange.Request))
		fmt.Fprintln(out, "< "+safetext.Clean(exchange.Answer))
	}

	fmt.Fprintln(help, line)
	fmt.Fprintln(help, "\n🔒 Your serial numbers, addresses, user names and passwords are hidden.")
	fmt.Fprintln(help, paint(help, styleWarning, "Please read the text before you send it: an issue is public."))
}
