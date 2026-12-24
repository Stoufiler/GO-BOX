package api

import (
	"os/exec"
	"strings"
	"testing"
)

func gponOutput(input string, ont *OntInfo) string {
	var out strings.Builder
	DisplayGponCommands(strings.NewReader(input), &out, ont)
	return out.String()
}

func TestDisplayGponCommands(t *testing.T) {
	ont := &OntInfo{SerialNumber: "SMBS031E9F7D", VendorID: "SMBS", HardwareVersion: "HW", ONTSoftwareVersion0: "V0", ONTSoftwareVersion1: "V1"}

	const optional = "## Only if the connection does not come up, also try these commands ##\nflash set HW_HWVER HW\n"

	for input, test := range map[string]struct{ want, dontWant string }{
		" alcl \n": {want: "flash set OMCC_VER 128\nflash set HW_HWVER HW\nflash set OMCI_SW_VER1 V0\nflash set OMCI_SW_VER2 V1\nflash set OMCI_TM_OPT 0\nflash set OMCI_OLT_MODE 1\n", dontWant: "Only if"},
		"HWTC\n":   {want: "flash set OMCC_VER 136\n" + optional, dontWant: "Unknown"},
		"XXXX\n":   {want: "Unknown OLT VENDOR ID, defaulting to 128\nExecute this command -> flash set OMCC_VER 128\n" + optional, dontWant: "136"},
		"":         {want: "flash set GPON_SN SMBS031E9F7D\nflash set PON_VENDOR_ID SMBS\n", dontWant: "OMCC_VER"},
	} {
		got := gponOutput(input, ont)
		if !strings.Contains(got, test.want) {
			t.Errorf("input %q: %q not found in:\n%s", input, test.want, got)
		}
		if strings.Contains(got, test.dontWant) {
			t.Errorf("input %q: unexpected %q in:\n%s", input, test.dontWant, got)
		}
	}
}

func TestDisplayGponCommandsWithMissingValues(t *testing.T) {
	got := gponOutput("ALCL\n", &OntInfo{})
	for _, name := range []string{"GPON_SN", "PON_VENDOR_ID", "HW_HWVER", "OMCI_SW_VER1", "OMCI_SW_VER2"} {
		if strings.Contains(got, "flash set "+name) || !strings.Contains(got, "# "+name+": "+notReported) {
			t.Errorf("%s must not be set to an empty value:\n%s", name, got)
		}
	}
}

// The commands are pasted in a root shell: a value sent by the box must not be
// able to run another command nor to alter what the terminal displays.
func TestFlashSetIsNotInjectable(t *testing.T) {
	for value, want := range map[string]string{
		"SMBS031E9F7D":       "flash set X SMBS031E9F7D\n",
		"v1 beta":            "flash set X 'v1 beta'\n",
		"a; reboot":          "flash set X 'a; reboot'\n",
		"$(reboot)":          "flash set X '$(reboot)'\n",
		"a'; reboot; '":      `flash set X 'a'\''; reboot; '\'''` + "\n",
		"a\nreboot":          "flash set X areboot\n",
		"a\x1b[2Jb":          "flash set X 'a[2Jb'\n",
		"\x1b\n":             "# X: " + notReported + "\n",
		"a\u202eb\u200bc":    "flash set X abc\n",
		"-rf":                "flash set X -rf\n",
		"SMBS`reboot`031E9F": "flash set X 'SMBS`reboot`031E9F'\n",
	} {
		var out strings.Builder
		printFlashSet(&out, "X", value)
		if out.String() != want {
			t.Errorf("value %q: got %q, want %q", value, out.String(), want)
		}
	}
}

func TestDisplayUDMInfos(t *testing.T) {
	var out strings.Builder
	DisplayUDMInfos(&out, 832, "58:00:00:00:00:A0", &DHCPInfo{Option60: "sagem\x1b[2J", Option90: "00:1a"})
	for _, want := range []string{
		"VLAN ID           : 832\n",
		"MAC Address Clone : 58:00:00:00:00:A0\n",
		"DHCP OPTION 60    : sagem[2J\n",
		"DHCP OPTION 77    : " + notReported + "\n",
		"DHCP OPTION 90    : 00:1a\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q not found in:\n%s", want, out.String())
		}
	}
}

func TestDisplayFunboxInfos(t *testing.T) {
	var out strings.Builder
	DisplayFunboxInfos(&out, 35, &PPPInfo{Username: "user", Password: "pass word"})
	DisplayFunboxInfos(&out, 0, &PPPInfo{Username: "user"})
	for _, want := range []string{
		"PPPoE Username : user\nPPPoE Password : pass word\nVLAN ID        : 35\n",
		"PPPoE Password : " + notReported + " https://www.orange.pl/moj-orange",
		"VLAN ID        : " + notReported,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q not found in:\n%s", want, out.String())
		}
	}
}

func TestErrorTextIsPrintable(t *testing.T) {
	client := newTestClient(t, map[string]string{
		"NMC.getWANStatus": `{"errors":[{"error":1,"description":"\u001b[2J\u001b]0;title\u0007first","info":"a"},{"error":2,"description":"second","info":"b"}]}`,
	})
	_, err := GetMacAddress(t.Context(), client)
	if err == nil {
		t.Fatal("expected an error")
	}
	want := "could not get MAC address: Error: 1, Description: [2J]0;titlefirst, Info: a; Error: 2, Description: second, Info: b"
	if got := ErrorText(err); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestDisplayConnection(t *testing.T) {
	for want, device := range map[string]*DeviceInfo{
		"connected to livebox !":                            nil,
		"connected to livebox (firmware 1.2) !":             {Firmware: "1.2"},
		"connected to Livebox Nautilus !":                   {Model: "Livebox Nautilus"},
		"connected to Livebox Nautilus[2J (firmware 1.2) !": {Model: "Livebox Nautilus\x1b[2J", Firmware: "1.2"},
	} {
		var out strings.Builder
		DisplayConnection(&out, "livebox", device)
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q not found in %q", want, out.String())
		}
	}
}

// Check the quoting with a real shell.
func TestShellQuote(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no shell on this system")
	}
	for _, value := range []string{"abc", "a b", "a'b", "''", `a"b\c`, "$(echo x)", "`echo x`", "a;b|c&d>e<f", "$HOME", "*", "~", "#a", "!a", "é"} {
		out, err := exec.CommandContext(t.Context(), sh, "-c", "printf %s "+shellQuote(value)).Output() // #nosec G204 -- this is the purpose of the test
		if err != nil || string(out) != value {
			t.Errorf("the shell reads %q as %q (error: %v)", value, out, err)
		}
	}
}
