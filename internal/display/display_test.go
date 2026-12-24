package display

import (
	"io"
	"strings"
	"testing"

	"github.com/Stoufiler/go-box/internal/box"
	"github.com/Stoufiler/go-box/internal/stick"
)

var ont = box.ONT{SerialNumber: "SMBS031E9F7D", VendorID: "SMBS", HardwareVersion: "HW", SoftwareVersion0: "V0", SoftwareVersion1: "V1"}

func output(display func(out io.Writer)) string {
	var out strings.Builder
	display(&out)
	return out.String()
}

func wantOutput(t *testing.T, got string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(got, want) {
			t.Errorf("%q not found in:\n%s", want, got)
		}
	}
}

func TestConnected(t *testing.T) {
	for want, device := range map[string]box.Device{
		"Connected to the box\n":                            {},
		"Connected to the box (firmware 1.2)\n":             {Firmware: "1.2"},
		"Connected to Livebox Nautilus\n":                   {Model: "Livebox Nautilus"},
		"Connected to Livebox Nautilus[2J (firmware 1.2)\n": {Model: "Livebox Nautilus\x1b[2J", Firmware: "1.2"},
	} {
		wantOutput(t, output(func(out io.Writer) { Connected(out, device) }), want)
	}
}

func TestONTCommands(t *testing.T) {
	wantOutput(t, output(func(out io.Writer) { ONTCommands(out, ont) }), "\nflash set GPON_SN SMBS031E9F7D\nflash set PON_VENDOR_ID SMBS\n")
}

func TestOLTCommands(t *testing.T) {
	const (
		identity = "flash set HW_HWVER HW\nflash set OMCI_SW_VER1 V0\nflash set OMCI_SW_VER2 V1\nflash set OMCI_TM_OPT 0\nflash set OMCI_OLT_MODE 1\n"
		optional = "\nOnly if the connection does not work at the end, also paste these lines:\n\n"
		unknown  = "does not know this vendor"
	)
	for vendor, test := range map[string]struct {
		want    string
		unknown bool
	}{
		"ALCL": {want: "flash set OMCC_VER 128\n" + identity},
		"HWTC": {want: "flash set OMCC_VER 136\n" + optional + identity},
		"XXXX": {want: "flash set OMCC_VER 128\n" + optional + identity, unknown: true},
		"":     {want: "flash set OMCC_VER 128\n" + optional + identity, unknown: true},
	} {
		got := output(func(out io.Writer) { OLTCommands(out, vendor, ont) })
		wantOutput(t, got, test.want)
		if strings.Contains(got, unknown) != test.unknown {
			t.Errorf("vendor %q: unexpected output:\n%s", vendor, got)
		}
	}
}

// The commands are pasted in a root shell: a value sent by the box must not run
// another command, nor be replaced by an empty one.
func TestCommandsAreSafe(t *testing.T) {
	got := output(func(out io.Writer) {
		ONTCommands(out, box.ONT{SerialNumber: "a\nreboot", VendorID: "$(reboot)"})
		OLTCommands(out, "ALCL", box.ONT{HardwareVersion: "a'; reboot #\x1b[2J", SoftwareVersion0: "\x1b"})
	})
	wantOutput(t, got,
		"flash set GPON_SN 'a reboot'\n",
		"flash set PON_VENDOR_ID '$(reboot)'\n",
		`flash set HW_HWVER 'a'\''; reboot #[2J'`+"\n",
		"# OMCI_SW_VER1: "+notReported+"\n",
		"# OMCI_SW_VER2: "+notReported+"\n",
	)
}

func TestLiveboxWAN(t *testing.T) {
	got := output(func(out io.Writer) {
		wan := box.LiveboxWAN{VLANID: 832, MACAddress: "58:00:00:00:00:A0", DHCP: box.DHCPOptions{VendorClass: "sagem\x1b[2J", Authentication: "00:1a"}}
		LiveboxWAN(out, 3, wan)
		LiveboxIPv6(out, 4, wan)
		Conclusion(out)
	})
	wantOutput(t, got,
		"Name                   : LEOX GPON\n",
		"VLAN ID                : 832\n",
		"MAC Address Clone      : 58:00:00:00:00:A0\n",
		"IPv4 Connection        : DHCP\n",
		"DHCP Client Option 60  : sagem[2J\n",
		"DHCP Client Option 77  : "+notReported+"\n",
		"DHCP Client Option 90  : 00:1a\n",
		"DHCP CoS               : 6\n",
		"IPv6 Connection        : DHCPv6\n",
		"DHCP Client Option 1   : 00:03:00:01:58:00:00:00:00:A0\n",
		"DHCP Client Option 11  : 001a\n",
		"DHCP Client Option 15  : "+notReported+"\n",
		"DHCP Client Option 16  : 0000040E0005736167656D1B5B324A\n",
		"DHCPv6 CoS             : 6\n",
		"Prefix Delegation Size : 56\n",
		guideURL,
	)
}

func TestFunboxWAN(t *testing.T) {
	const help = "https://www.orange.pl/moj-orange"

	got := output(func(out io.Writer) {
		FunboxWAN(out, 3, box.FunboxWAN{VLANID: 35, PPPoE: box.PPPoE{Username: "user", Password: "pass word"}})
	})
	wantOutput(t, got, "VLAN ID                : 35\nIPv4 Connection        : PPPoE\nPPPoE Username         : user\nPPPoE Password         : pass word\n")
	if strings.Contains(got, help) {
		t.Errorf("unexpected help in:\n%s", got)
	}

	got = output(func(out io.Writer) { FunboxWAN(out, 3, box.FunboxWAN{}) })
	wantOutput(t, got, "VLAN ID                : "+notReported+"\n", "PPPoE Password         : "+notReported+"\n", help)
	if strings.Contains(got, "IPv6") {
		t.Errorf("unexpected IPv6 settings, they are the ones of Orange France:\n%s", got)
	}
}

// The texts sent by the stick must not control the terminal, and the status is
// made to be shared.
func TestStickStatusIsSafe(t *testing.T) {
	got := output(func(out io.Writer) {
		StickStatus(out, stick.Status{
			Model: "LXT\x1b[2J", Firmware: "V3", State: "O9", ReceivedPower: "?\x1b[2J", Temperature: "?\x1b[2J",
			Settings: []stick.Setting{{Name: stick.SerialNumber, Value: "SMBS031E9F7D"}, {Name: stick.VendorID, Value: "a\nb\x1b[31m"}},
		})
		StickStatus(out, stick.Status{State: stick.Accepted, Settings: []stick.Setting{{Name: stick.SerialNumber, Value: "é"}}})
		OLTVendor(out, "AL\x1b[2JCL")
		OLTVendor(out, "")
		StickChanges(out, []stick.Setting{{Name: stick.VendorID, Value: "SMBS"}}, map[string]string{stick.VendorID: "\x1b[2JHWTC"})
	})
	wantOutput(t, got,
		"Connected to LXT[2J (firmware V3)\n", "Received light : ?[2J\n", "Temperature    : ?[2J\n",
		"does not give its state", "(OltVendorId): AL[2JCL\n", "GPON_SN        : SMBS********\n", "PON_VENDOR_ID  : a b[31m\n",
		"unknown (this is not a problem)", "GPON_SN        : é********\n", "PON_VENDOR_ID  : [2JHWTC -> SMBS\n",
	)
	if strings.ContainsAny(got, "\x1b") || strings.Contains(got, "031E9F7D") {
		t.Errorf("unsafe output:\n%q", got)
	}
}

func TestStickMeasures(t *testing.T) {
	for power, want := range map[string]string{
		"-inf dBm": "none\n", "-21.549 dBm": "-21.549 dBm, good\n", "-29 dBm": "too weak", "-3 dBm": "too strong", "unknown": "unknown\n",
	} {
		wantOutput(t, output(func(out io.Writer) { StickStatus(out, stick.Status{ReceivedPower: power}) }), "Received light : ", want)
	}
	for temperature, want := range map[string]string{"37.398438 C": ": 37 °C\n", "80.1 C": "80 °C, too hot"} {
		wantOutput(t, output(func(out io.Writer) { StickStatus(out, stick.Status{Temperature: temperature}) }), want)
	}
}
