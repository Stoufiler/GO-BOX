package stick

import (
	"context"
	"errors"
	"net"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Stoufiler/go-box/internal/box"
	"github.com/Stoufiler/go-box/internal/stick/sticktest"
)

var (
	ont  = box.ONT{SerialNumber: "SMBS031E9F7D", VendorID: "SMBS", HardwareVersion: "HW", SoftwareVersion0: "V0", SoftwareVersion1: "V1"}
	fast = Timing{Retry: time.Millisecond, Appear: 200 * time.Millisecond, Refused: 20 * time.Millisecond, Restart: time.Millisecond, Return: 200 * time.Millisecond, Accept: 50 * time.Millisecond}
)

func dial(t *testing.T, simulated *sticktest.Stick) (connection *Stick, address string) {
	t.Helper()
	address = simulated.Start(t)
	connection, err := Dial(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(connection.Close)
	return connection, address
}

func TestConfigureAStick(t *testing.T) {
	simulated := &sticktest.Stick{SerialNumber: ont.SerialNumber, OLTVendorID: "alcl"}
	connection, address := dial(t, simulated)

	if value, err := connection.Read(SerialNumber); err != nil || value != "HWTC00000000" {
		t.Fatalf("serial number before: %q, %v", value, err)
	}
	if value, err := connection.Read("UNKNOWN"); err != nil || value != "" {
		t.Errorf("unknown setting: %q, %v", value, err)
	}
	if err := connection.Write(Identity(ont)); err != nil {
		t.Fatal(err)
	}
	if state, err := connection.State(); err != nil || state != "O2" {
		t.Errorf("state before the restart: %q, %v", state, err)
	}

	connection, err := Restart(t.Context(), connection, address, fast)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	var states []State
	if state, err := connection.WaitAccepted(t.Context(), fast, func(s State) { states = append(states, s) }); err != nil || state != Accepted {
		t.Errorf("state after the restart: %q, %v", state, err)
	}
	if !slices.Equal(states, []State{Accepted}) {
		t.Errorf("states: %q", states)
	}
	if vendor, err := connection.OLTVendorID(); err != nil || vendor != "ALCL" {
		t.Errorf("vendor: %q, %v", vendor, err)
	}
}

func TestEmptyVendor(t *testing.T) {
	connection, _ := dial(t, &sticktest.Stick{})
	if vendor, err := connection.OLTVendorID(); err != nil || vendor != "" {
		t.Errorf("vendor: %q, %v", vendor, err)
	}
}

func TestStickThatIsNotAccepted(t *testing.T) {
	connection, _ := dial(t, &sticktest.Stick{NoLight: true})
	calls := 0
	state, err := connection.WaitAccepted(t.Context(), fast, func(State) { calls++ })
	if err != nil || state != "O1" || calls != 1 {
		t.Errorf("got state %q, %d calls, %v", state, calls, err)
	}
}

// The values come from the box and are typed in a root shell.
func TestUnsafeValuesAreNotSent(t *testing.T) {
	simulated := &sticktest.Stick{}
	connection, _ := dial(t, simulated)
	for _, value := range []string{"", "a;reboot", "$(reboot)", "a b", "`reboot`", "a\nreboot", "a|b", "a>b", "é", strings.Repeat("a", 65)} {
		err := connection.Write([]Setting{{VendorID, "SMBS"}, {SerialNumber, value}})
		if err == nil {
			t.Errorf("%q was accepted", value)
		}
	}
	if commands := simulated.Commands(); len(commands) != 0 {
		t.Errorf("commands sent: %q", commands)
	}
}

func TestWriteChecksWhatIsStored(t *testing.T) {
	connection, _ := dial(t, &sticktest.Stick{ReadOnly: true})
	if err := connection.Write(Identity(ont)); err == nil || !strings.Contains(err.Error(), "did not store GPON_SN") {
		t.Errorf("got error %v", err)
	}
}

func TestDevicesThatCannotBeConfigured(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0") //nolint:noctx // Closed just after.
	if err != nil {
		t.Fatal(err)
	}
	closed := listener.Addr().String()
	_ = listener.Close()

	for name, test := range map[string]struct {
		address string
		want    error
	}{
		"other password": {(&sticktest.Stick{Password: "other"}).Start(t), ErrLogin},
		"other device":   {(&sticktest.Stick{OtherDevice: true}).Start(t), ErrNotLEOX},
		"no port":        {closed, ErrTelnetClosed},
		"old session":    {(&sticktest.Stick{Busy: true}).Start(t), ErrBusy},
		"no device":      {"127.0.0.1:99999", ErrNoAnswer},
	} {
		if _, err := Wait(t.Context(), test.address, fast); !errors.Is(err, test.want) {
			t.Errorf("%s: got error %v, want %v", name, err, test.want)
		}
	}
}

func TestWaitStopsWithTheContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	slow := fast
	slow.Appear, slow.Retry = time.Hour, time.Hour
	if _, err := Wait(ctx, "127.0.0.1:99999", slow); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got error %v", err)
	}
}

// A real stick refuses telnet until its restart when a client leaves too early.
func TestDialDoesNotBlockTheStick(t *testing.T) {
	address := (&sticktest.Stick{}).Start(t)
	for _, delay := range []time.Duration{time.Millisecond, 10 * time.Millisecond, 35 * time.Millisecond, 60 * time.Millisecond} {
		ctx, cancel := context.WithTimeout(t.Context(), delay)
		if stick, err := Dial(ctx, address); err == nil {
			stick.Close()
		}
		cancel()
		stick, err := Dial(t.Context(), address)
		if err != nil {
			t.Fatalf("stopped after %s: %v", delay, err)
		}
		stick.Close()
	}

	conn, err := net.Dial("tcp", address) //nolint:noctx // Closed immediately.
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	time.Sleep(100 * time.Millisecond)
	if _, err := Dial(t.Context(), address); !errors.Is(err, ErrBusy) {
		t.Errorf("the simulated stick does not block like a real one: %v", err)
	}
}

func TestReadStatus(t *testing.T) {
	simulated := &sticktest.Stick{SerialNumber: "HWTC00000000", Busy: true}
	got, err := ReadStatus(t.Context(), simulated.Start(t))
	if err != nil {
		t.Fatal(err)
	}
	want := Status{
		Model: "LXT-010S-H", Firmware: "V3.3.4L4rc4", State: Accepted, ReceivedPower: "-21.549021 dBm", Temperature: "37.398438 C",
		Settings: []Setting{
			{"GPON_SN", "HWTC00000000"}, {"PON_VENDOR_ID", "HWTC"}, {"OMCC_VER", "128"}, {"HW_HWVER", ""},
			{"OMCI_SW_VER1", ""}, {"OMCI_SW_VER2", ""}, {"OMCI_TM_OPT", "0"}, {"OMCI_OLT_MODE", "1"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}

	for name, test := range map[string]struct {
		stick *sticktest.Stick
		want  error
	}{
		"other password": {&sticktest.Stick{Password: "other"}, ErrLogin},
		"other device":   {&sticktest.Stick{OtherDevice: true}, ErrNotLEOX},
		"no web page":    {&sticktest.Stick{NoWeb: true}, ErrNotLEOX},
	} {
		if _, err := ReadStatus(t.Context(), test.stick.Start(t)); !errors.Is(err, test.want) {
			t.Errorf("%s: got error %v, want %v", name, err, test.want)
		}
	}
	if _, err := ReadStatus(t.Context(), "127.0.0.1:99999"); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("no device: got error %v", err)
	}
}

func TestForOLT(t *testing.T) {
	for vendor, want := range map[string]struct {
		version  string
		known    bool
		required int
	}{
		"ALCL": {"128", true, 6},
		"HWTC": {"136", true, 1},
		"ARLT": {"128", false, 1},
		"":     {"128", false, 1},
	} {
		got := ForOLT(vendor, ont)
		if got.KnownVendor != want.known || len(got.Required) != want.required || got.Required[0] != (Setting{"OMCC_VER", want.version}) {
			t.Errorf("%q: got %+v", vendor, got)
		}
		if all := append(got.Required, got.IfNeeded...); len(all) != 6 || all[1] != (Setting{"HW_HWVER", "HW"}) {
			t.Errorf("%q: incomplete settings: %+v", vendor, all)
		}
	}
}
