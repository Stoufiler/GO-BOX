package cli

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Stoufiler/go-box/internal/box/boxtest"
)

// run runs GO-BOX and returns what it displays on the standard output and on the
// error output.
func run(t *testing.T, input string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut strings.Builder
	app := New("test")
	app.Reader, app.Writer, app.ErrWriter = strings.NewReader(input), &out, &errOut
	err = app.Run(t.Context(), append([]string{"GO-BOX"}, args...))
	return out.String(), errOut.String(), err
}

func startBox(t *testing.T, responses boxtest.Responses) (address string) {
	t.Helper()
	t.Setenv(passwordVariable, boxtest.Password)
	server := httptest.NewServer(responses)
	t.Cleanup(server.Close)
	return server.URL
}

func TestCommands(t *testing.T) {
	const (
		noONT   = "This box has no built-in fiber modem"
		dhcp    = "DHCP OPTION 77    : abc"
		pppoe   = "PPPoE Password    : s3cr3t"
		gpon    = "flash set GPON_SN SMBS031E9F7D"
		omcc    = "flash set OMCC_VER 136"
		missing = "# GPON_SN: (not given by the box)"
	)
	for name, test := range map[string]struct {
		command, ont   string
		want, dontWant []string
	}{
		"livebox":              {command: "livebox", want: []string{"Connected to Livebox 5", gpon, omcc, dhcp}, dontWant: []string{noONT, pppoe}},
		"livebox without ONT":  {command: "livebox", ont: boxtest.NoONT, want: []string{noONT, dhcp}, dontWant: []string{"flash set"}},
		"funbox":               {command: "funbox", want: []string{gpon, omcc, pppoe}, dontWant: []string{noONT, dhcp}},
		"funbox without ONT":   {command: "funbox", ont: boxtest.NoONT, want: []string{noONT, pppoe}, dontWant: []string{"flash set"}},
		"funbox with no value": {command: "funbox", ont: `{"status":{}}`, want: []string{missing, pppoe}, dontWant: []string{gpon}},
	} {
		t.Run(name, func(t *testing.T) {
			responses := boxtest.Livebox()
			if test.ont != "" {
				responses = responses.With("NeMo.Intf.veip0.getMIBs", test.ont)
			}
			got, stderr, err := run(t, " hwtc \n", "--ip", startBox(t, responses), test.command)
			if err != nil || stderr != "" {
				t.Fatalf("unexpected error: %v %s", err, stderr)
			}
			for _, want := range test.want {
				if !strings.Contains(got, want) {
					t.Errorf("%q not found in:\n%s", want, got)
				}
			}
			for _, dontWant := range test.dontWant {
				if strings.Contains(got, dontWant) {
					t.Errorf("unexpected %q in:\n%s", dontWant, got)
				}
			}
		})
	}
}

func TestNothingIsDisplayedBeforeEverythingIsRead(t *testing.T) {
	address := startBox(t, boxtest.Livebox().With("NeMo.Intf.data.getMIBs", "broken"))
	got, _, err := run(t, "", "--ip", address, "livebox")
	if err == nil || got != "" {
		t.Errorf("got error %v and output:\n%s", err, got)
	}
}

func TestDebugIsSeparateFromTheInstructions(t *testing.T) {
	address := startBox(t, boxtest.Livebox())
	stdout, stderr, err := run(t, "", "--ip", address, "--debug", "livebox")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stdout, "[debug]") {
		t.Errorf("unexpected debug lines in:\n%s", stdout)
	}
	for line := range strings.Lines(stderr) {
		if !strings.HasPrefix(line, "[debug]") {
			t.Errorf("unexpected line %q", line)
		}
	}
}

func TestHelpDoesNotLeakThePassword(t *testing.T) {
	t.Setenv(passwordVariable, "hunter2")

	for _, args := range [][]string{
		{"--help"},
		{"livebox", "--help"},
		{"--password", "hunter2", "--help"},
	} {
		stdout, stderr, err := run(t, "", args...)
		if err != nil {
			t.Errorf("%v: unexpected error: %v", args, err)
		}
		if strings.Contains(stdout+stderr, "hunter2") {
			t.Errorf("%v: the help contains the password:\n%s%s", args, stdout, stderr)
		}
	}
}

func TestMistakesAreExplained(t *testing.T) {
	address := startBox(t, boxtest.Livebox())
	for want, args := range map[string][]string{
		`the command "livebux" does not exist`: {"livebux"},
		`"192.168.1.1/admin" is not a valid`:   {"--ip", "192.168.1.1/admin", "livebox"},
		"wrong password":                       {"--ip", address, "--password", "wrong", "livebox"},
	} {
		if _, _, err := run(t, "", args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: got error %v, want one containing %q", args, err, want)
		}
	}
}

func TestHelpIsDisplayedWithoutCommand(t *testing.T) {
	got, _, err := run(t, "")
	if err != nil || !strings.Contains(got, "GO-BOX livebox") {
		t.Errorf("got error %v and output:\n%s", err, got)
	}
}
