package cli

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Stoufiler/go-box/internal/box/boxtest"
	"github.com/Stoufiler/go-box/internal/stick"
	"github.com/Stoufiler/go-box/internal/stick/sticktest"
)

const serialNumber = "SMBS031E9F7D" // The one of boxtest.

func useFastStick(t *testing.T) {
	t.Helper()
	previous := stickTiming
	t.Cleanup(func() { stickTiming = previous })
	stickTiming = stick.Timing{
		Retry: time.Millisecond, Appear: 300 * time.Millisecond, Refused: 10 * time.Millisecond,
		Restart: time.Millisecond, Return: 300 * time.Millisecond, Accept: 20 * time.Millisecond,
	}
}

// wantInOrder checks that the texts are displayed, in this order.
func wantInOrder(t *testing.T, got string, wanted ...string) {
	t.Helper()
	rest := got
	for _, want := range wanted {
		_, after, found := strings.Cut(rest, want)
		if !found {
			t.Fatalf("%q not found, or not in the right order, in:\n%s", want, got)
		}
		rest = after
	}
}

func written(simulated *sticktest.Stick) []string {
	return slices.DeleteFunc(simulated.Commands(), func(command string) bool {
		return command != "reboot" && !strings.HasPrefix(command, "flash set ")
	})
}

func TestInstallation(t *testing.T) {
	const (
		serial  = "flash set GPON_SN SMBS031E9F7D"
		vendor  = "flash set PON_VENDOR_ID SMBS"
		manual  = "paste these lines"
		publicI = "must display a public IP address"
	)
	complete := []string{"flash set HW_HWVER HW", "flash set OMCI_SW_VER1 V0", "flash set OMCI_SW_VER2 V1", "flash set OMCI_TM_OPT 0", "flash set OMCI_OLT_MODE 1"}

	for name, test := range map[string]struct {
		stick    *sticktest.Stick
		command  string
		input    string
		commands []string
		want     []string
		dontWant string
	}{
		"Alcatel": {
			stick: &sticktest.Stick{SerialNumber: serialNumber, OLTVendorID: "ALCL"}, command: "livebox", input: "y\ny\n\n\ny\n",
			// OMCC_VER already has the right value.
			commands: append(append([]string{serial, vendor, "reboot"}, complete...), "reboot"),
			want: []string{
				"1. Configure the GPON stick", "HWTC00000000 -> SMBS031E9F7D", "Written and checked",
				"2. Configure the UDM", "Option 90", "Do it now", "3. Move the fiber", "O5: Orange accepts",
				"HW_HWVER", "O5: Orange accepts", "4. Move the stick", publicI, "5. Optional: add IPv6", "Keep these values private",
			},
			dontWant: manual,
		},
		"Huawei, with a Funbox": {
			stick: &sticktest.Stick{SerialNumber: serialNumber, OLTVendorID: "HWTC"}, command: "funbox", input: "yes\ny\n\n\ny\n",
			commands: []string{serial, vendor, "reboot", "flash set OMCC_VER 136", "reboot"},
			want:     []string{"2. Configure the UDM", "PPPoE Password", "OMCC_VER", "Only if the connection does not work", "4. Move the stick"},
			dontWant: "IPv6",
		},
		"empty vendor": {
			stick: &sticktest.Stick{SerialNumber: serialNumber}, command: "livebox", input: "y\ny\n\n\ny\n",
			commands: append(append([]string{serial, vendor, "reboot"}, complete...), "reboot"),
			want:     []string{"unknown (this is not a problem)", "4. Move the stick", "speed of port 10 must be Auto"},
			dontWant: "Only if the connection does not work",
		},
		"the user refuses the last changes": {
			stick: &sticktest.Stick{SerialNumber: serialNumber, OLTVendorID: "HWTC"}, command: "livebox", input: "y\ny\n\n\nn\n",
			commands: []string{serial, vendor, "reboot"},
			want:     []string{"Write these values", "flash set OMCC_VER 136", "4. Move the stick"},
		},
		"the user refuses the first changes": {
			stick: &sticktest.Stick{SerialNumber: serialNumber}, command: "livebox", input: "y\nn\nHWTC\n",
			want:     []string{"Write these values", manual, serial, "flash set OMCC_VER 136", "3. Configure the UDM", "4. Optional: add IPv6"},
			dontWant: "Move the fiber to the stick",
		},
		"no light": {
			stick: &sticktest.Stick{SerialNumber: serialNumber, NoLight: true}, command: "livebox", input: "y\ny\n\n\n\nstop\n",
			commands: []string{serial, vendor, "reboot", "reboot"},
			want:     []string{"Option 90", "O1: no light", "Press Enter to check again", "O1: no light", "To get the Internet back", "flash set OMCC_VER 128", "4. Optional: add IPv6"},
			dontWant: publicI,
		},
		"another device": {
			stick: &sticktest.Stick{OtherDevice: true}, command: "livebox", input: "y\nALCL\n",
			want: []string{"does not answer like a LEOX stick", manual, serial, "3. Configure the UDM"},
		},
		"a stick that does not store": {
			stick: &sticktest.Stick{ReadOnly: true}, command: "livebox", input: "y\ny\n",
			commands: []string{serial},
			want:     []string{"did not store GPON_SN", manual, serial, "3. Configure the UDM"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			useFastStick(t)
			got, _, err := run(t, test.input, "--ip", startBox(t, boxtest.Livebox()), "--stick-ip", test.stick.Start(t), test.command)
			if err != nil {
				t.Fatal(err)
			}
			wantInOrder(t, got, test.want...)
			if test.dontWant != "" && strings.Contains(got, test.dontWant) {
				t.Errorf("unexpected %q in:\n%s", test.dontWant, got)
			}
			if commands := written(test.stick); !slices.Equal(commands, test.commands) {
				t.Errorf("commands:\n%q\nwant:\n%q", commands, test.commands)
			}
		})
	}
}

// A second run must not write anything again.
func TestInstallationOfAStickThatIsReady(t *testing.T) {
	useFastStick(t)
	simulated := &sticktest.Stick{SerialNumber: serialNumber, OLTVendorID: "ALCL"}
	box, address := startBox(t, boxtest.Livebox()), simulated.Start(t)
	for range 2 {
		if _, _, err := run(t, "y\ny\n\n\ny\n", "--ip", box, "--stick-ip", address, "livebox"); err != nil {
			t.Fatal(err)
		}
	}
	commands := written(simulated)
	if last := commands[len(commands)-2:]; !slices.Equal(last, []string{"reboot", "reboot"}) {
		t.Errorf("the second run wrote again: %q", commands)
	}
}

func TestStickValuesFromTheBoxAreChecked(t *testing.T) {
	useFastStick(t)
	simulated := &sticktest.Stick{}
	responses := boxtest.Livebox().With("NeMo.Intf.veip0.getMIBs", `{"status":{"gpon":{"veip0":{"SerialNumber":"a;reboot","VendorId":"SMBS"}}}}`)
	got, _, err := run(t, "y\n\n", "--ip", startBox(t, responses), "--stick-ip", simulated.Start(t), "livebox")
	if err != nil {
		t.Fatal(err)
	}
	wantInOrder(t, got, "unexpected characters", "flash set GPON_SN 'a;reboot'")
	if commands := simulated.Commands(); len(commands) != 0 {
		t.Errorf("commands sent: %q", commands)
	}
}

func TestStickCommand(t *testing.T) {
	const (
		canConfigure    = "GO-BOX can configure this stick"
		cannotConfigure = "keeps an old telnet session"
	)
	for name, test := range map[string]struct {
		stick    *sticktest.Stick
		want     []string
		dontWant string
	}{
		"complete":    {&sticktest.Stick{}, []string{"LXT-010S-H (firmware V3.3.4L4rc4)", "O5: Orange accepts", "-21.549021 dBm, good", "37 °C", "HWTC********", "The stick works", "ALCL", canConfigure}, cannotConfigure},
		"old session": {&sticktest.Stick{Busy: true}, []string{"LXT-010S-H", "O5: Orange accepts", "HWTC********", "The stick works", cannotConfigure}, canConfigure},
		"no web":      {&sticktest.Stick{NoWeb: true}, []string{"O5: Orange accepts", "HWTC********", "HW_HWVER       : (empty)", "The stick works", "ALCL", canConfigure}, "Received light"},
	} {
		t.Run(name, func(t *testing.T) {
			test.stick.SerialNumber, test.stick.OLTVendorID = "HWTC00000000", "ALCL"
			got, _, err := run(t, "", "--stick-ip", test.stick.Start(t), "stick")
			if err != nil {
				t.Fatal(err)
			}
			wantInOrder(t, got, append(test.want, "You can share this result")...)
			if strings.Contains(got, "HWTC00000000") || strings.Contains(got, test.dontWant) {
				t.Errorf("unexpected output:\n%s", got)
			}
			if commands := written(test.stick); len(commands) != 0 {
				t.Errorf("the command changed the stick: %q", commands)
			}
		})
	}
}

func TestStickCommandExplainsTheProblem(t *testing.T) {
	got, _, err := run(t, "", "--stick-ip", (&sticktest.Stick{NoLight: true}).Start(t), "stick")
	if err != nil {
		t.Fatal(err)
	}
	wantInOrder(t, got, "O1: no light", "each plug must have the color")

	for want, address := range map[string]string{
		"no answer from the stick at":         "127.0.0.1:99999",
		"keeps an old telnet session":         (&sticktest.Stick{Busy: true, NoWeb: true}).Start(t),
		"does not answer like a LEOX stick":   (&sticktest.Stick{OtherDevice: true}).Start(t),
		"refuses the usual user name and pas": (&sticktest.Stick{Password: "other"}).Start(t),
	} {
		if _, _, err := run(t, "", "--stick-ip", address, "stick"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got error %v, want one containing %q", err, want)
		}
	}
}
