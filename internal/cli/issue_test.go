package cli

import (
	"strings"
	"testing"

	"github.com/Stoufiler/go-box/internal/box/boxtest"
)

func TestIssue(t *testing.T) {
	address := startBox(t, boxtest.Livebox().With("NeMo.Intf.data.getMIBs", `{"status":{"dhcp":{"dhcp_data":{"SentOption":{"90":{"Value":"PRIVATE"}}}}}}`))

	for _, arguments := range [][]string{{"--debug"}, {"--debug", "livebox"}, {"livebox", "--debug"}, {"--issue"}} {
		report, help, err := run(t, "", append([]string{"--ip", address}, arguments...)...)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"GO-BOX                 : test (", "Address                : HTTP, other address", "Box                    : Livebox 5", "Firmware               : 1.2.3",
			"Connection             : OK", "Fiber modem (ONT)      : OK", "Funbox settings        : OK",
			"Livebox settings       : could not decode the DHCP option 90",
			"> http NMC.getWANStatus\n< 200 {",
		} {
			if !strings.Contains(report, want) {
				t.Errorf("%q not found in:\n%s", want, report)
			}
		}
		for _, private := range []string{"PRIVATE", boxtest.Password, "127.0.0.1", "SMBS031E9F7D", "58:00", "user@orange.pl", "s3cr3t"} {
			if strings.Contains(report, private) {
				t.Errorf("%q must be hidden in:\n%s", private, report)
			}
		}
		if n := strings.Count(report, "NMC.getWANStatus"); n != 1 {
			t.Errorf("the same answer is displayed %d times", n)
		}
		if !strings.Contains(help, "https://github.com/Stoufiler/GO-BOX/issues/new") {
			t.Errorf("the help does not tell where to send the report:\n%s", help)
		}
	}
}

func TestIssueWhenTheConnectionFails(t *testing.T) {
	address := startBox(t, boxtest.Livebox())
	report, _, err := run(t, "", "--ip", address, "--password", "wrong-one", "--debug")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report, "Connection             : wrong password") || !strings.Contains(report, "< 401") || strings.Contains(report, "wrong-one") {
		t.Errorf("unexpected report:\n%s", report)
	}
}

func TestDescribeAddress(t *testing.T) {
	for address, want := range map[string]string{
		"192.168.1.1":          "HTTP, default address",
		"https://192.168.1.1/": "HTTPS, default address",
		"192.168.1.10":         "HTTP, other address",
		"https://my-box.home":  "HTTPS, other address",
	} {
		if got := describeAddress(address); got != want {
			t.Errorf("describeAddress(%q) = %q, want %q", address, got, want)
		}
	}
}
