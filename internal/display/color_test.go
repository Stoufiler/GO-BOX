package display

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Stoufiler/go-box/internal/box"
)

// everything prints all the instructions, with values that try to add colors.
func everything(out io.Writer) {
	ont := box.ONT{SerialNumber: "SMBS1", VendorID: "a\x1b[35m"}
	PasswordQuestion(out, "192.168.1.1\x1b[35m")
	Reading(out)
	Error(out, errors.New("error\x1b[35m"))
	Connected(out, box.Device{Model: "Livebox\x1b[35m"})
	NoONT(out)
	ONTCommands(out, ont)
	OLTQuestion(out)
	OLTCommands(out, "ALCL", ont)
	OLTCommands(out, "XXXX", ont)
	LiveboxWAN(out, 3, box.LiveboxWAN{VLANID: 832, MACAddress: "58:00:00:00:00:A0\x1b[35m"})
	FunboxWAN(out, 3, box.FunboxWAN{})
	Issue(io.Discard, out, IssueReport{})
}

func TestColors(t *testing.T) {
	colored := output(func(out io.Writer) { everything(colorWriter{out}) })
	wantOutput(t, colored,
		"\x1b[1;36m===== 1. Configure the GPON stick =====\x1b[0m\n",
		"\x1b[31m❌ error[35m\x1b[0m\n",
		"\x1b[32mflash set GPON_SN SMBS1\x1b[0m\n",
		"\x1b[32momcicli mib get 131\x1b[0m\n",
		"\x1b[33m# HW_HWVER: "+notReported+"\x1b[0m\n",
		"VLAN ID                : \x1b[32m832\x1b[0m\n",
		"DHCP Client Option 60  : \x1b[33m"+notReported+"\x1b[0m\n",
		"\x1b[32m"+colorLegend+"\x1b[0m\n",
	)
	if strings.Contains(colored, "\x1b[35m") {
		t.Errorf("a value of the box changed the colors:\n%q", colored)
	}

	// The colors must not change the text to copy.
	plain := output(everything)
	if strings.Contains(plain, "\x1b") || strings.Contains(plain, colorLegend) {
		t.Errorf("unexpected colors:\n%q", plain)
	}
	withoutColors := regexp.MustCompile(`\x1b\[[\d;]+m`).ReplaceAllString(colored, "")
	if got := strings.Replace(withoutColors, colorLegend+"\n", "", 1); got != plain {
		t.Errorf("the colors change the text:\n%s\nwant:\n%s", got, plain)
	}
}

func TestNoColorsOutsideOfATerminal(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()

	for name, out := range map[string]io.Writer{"buffer": &bytes.Buffer{}, "file": file} {
		if hasColors(WithColors(out)) {
			t.Errorf("unexpected colors in a %s", name)
		}
	}
}
