// Package stick configures a LEOX GPON stick through telnet.
package stick

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/Stoufiler/go-box/internal/safetext"
)

// DefaultAddress is the address of a new stick.
const DefaultAddress = "192.168.100.1"

const telnetPort = "23"

// The credentials of all the LEOX sticks, which are public:
// https://hack-gpon.org/ont-leox-lxt-010s-h/
const (
	username = "leox"
	password = "leolabs_7" // #nosec G101 -- public default password
)

var (
	// ErrNoAnswer is returned when nothing answers at the address of the stick.
	ErrNoAnswer = errors.New("no answer from the stick")
	// ErrTelnetClosed is returned when a device refuses telnet.
	ErrTelnetClosed = errors.New("the stick refuses the telnet connection")
	// ErrBusy is returned when the stick closes the connection immediately. It only
	// accepts one session, and it does not forget the ones that were interrupted
	// before the login prompt: only a restart does it.
	ErrBusy = errors.New("the stick already has a telnet session")
	// ErrLogin is returned when the usual credentials do not work.
	ErrLogin = errors.New("the stick refuses the usual user name and password")
	// ErrNotLEOX is returned when the device does not have the settings of a LEOX
	// stick. GO-BOX does not write anything on it.
	ErrNotLEOX = errors.New("this device does not answer like a LEOX stick")
)

// windowsConnectionRefused is WSAECONNREFUSED. The syscall package of Windows does
// not have the same value.
const windowsConnectionRefused = syscall.Errno(10061)

const commandTimeout = 30 * time.Second

// The stick needs a moment to forget a session that has just ended.
const (
	busyAttempts = 5
	busyDelay    = 300 * time.Millisecond
)

// The end of a command. The quotes make the text typed by GO-BOX, which the stick
// displays too, different from the text to wait for.
const (
	typedEnd = `echo GOBOX"_"END`
	shownEnd = "GOBOX_END"
)

var (
	endPattern      = regexp.MustCompile(shownEnd)
	busyPattern     = regexp.MustCompile(`^\s*(CLI busy|$)`)
	loginPattern    = regexp.MustCompile(`(?i)login: *$`)
	passwordPattern = regexp.MustCompile(`(?i)password: *$`)
	// After the password, the stick displays the prompt of the shell, or asks for
	// the user name again.
	resultPattern = regexp.MustCompile(`(?i)[#$>] *$|incorrect|login: *$`)
	promptPattern = regexp.MustCompile(`[#$>] *$`)

	statePattern  = regexp.MustCompile(`(?i)ONU state:.*\((O[1-7])\)`)
	vendorPattern = regexp.MustCompile(`(?m)^OltVendorId:[ \t]*([^\n]*)$`)
	// valuePattern matches the values that GO-BOX accepts to type in the root shell
	// of the stick. They come from the box.
	valuePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

// Stick is a connection to a GPON stick.
type Stick struct {
	telnet *telnet
}

// Dial connects to a stick. The address may contain a port. The connection is
// closed when the context is done.
func Dial(ctx context.Context, address string) (*Stick, error) {
	for attempt := 1; ; attempt++ {
		stick, err := dialOnce(ctx, address)
		if !errors.Is(err, ErrBusy) || attempt == busyAttempts {
			return stick, err
		}
		if err := sleep(ctx, busyDelay); err != nil {
			return nil, err
		}
	}
}

func dialOnce(ctx context.Context, address string) (*Stick, error) {
	if _, _, err := net.SplitHostPort(address); err != nil {
		address = net.JoinHostPort(address, telnetPort)
	}
	connection, err := dialTelnet(ctx, address)
	switch {
	case errors.Is(err, syscall.ECONNREFUSED), errors.Is(err, windowsConnectionRefused):
		return nil, fmt.Errorf("%w: %w", ErrTelnetClosed, err)
	case err != nil:
		return nil, fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}

	stick := &Stick{telnet: connection}
	if err := stick.login(); err != nil {
		stick.Close()
		return nil, err
	}
	return stick, nil
}

// Close closes the connection.
func (s *Stick) Close() { s.telnet.close() }

func (s *Stick) login() error {
	greeting, err := s.telnet.readUntil(loginPattern, commandTimeout)
	s.telnet.negotiated()
	switch {
	case errors.Is(err, io.EOF) && busyPattern.MatchString(greeting):
		return fmt.Errorf("%w: %w", ErrBusy, err)
	case err != nil:
		return fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	if err := s.telnet.sendLine(username); err != nil {
		return err
	}
	if _, err := s.telnet.readUntil(passwordPattern, commandTimeout); err != nil {
		return err
	}
	if err := s.telnet.sendLine(password); err != nil {
		return err
	}
	answer, err := s.telnet.readUntil(resultPattern, commandTimeout)
	if err != nil {
		return err
	}
	if !promptPattern.MatchString(answer) {
		return ErrLogin
	}
	return nil
}

// run runs a command and returns what the stick displays, including the command.
func (s *Stick) run(command string) (string, error) {
	if err := s.telnet.sendLine(command + "; " + typedEnd); err != nil {
		return "", fmt.Errorf("could not send a command to the stick: %w", err)
	}
	return s.telnet.readUntil(endPattern, commandTimeout)
}

// Read returns the value of a setting. It is empty if the stick does not have it.
func (s *Stick) Read(name string) (string, error) {
	output, err := s.run("flash get " + name)
	if err != nil {
		return "", err
	}
	value, _ := findValue(output, name)
	return value, nil
}

// Settings returns all the settings that GO-BOX can write, with their values.
func (s *Stick) Settings() ([]Setting, error) {
	names := []string{SerialNumber, VendorID, omccVersion, hardwareVersion, softwareVersion0, softwareVersion1, trafficMode, oltMode}
	settings := make([]Setting, 0, len(names))
	for _, name := range names {
		value, err := s.Read(name)
		if err != nil {
			return nil, err
		}
		settings = append(settings, Setting{name, value})
	}
	return settings, nil
}

// Check returns an error if the device is not a LEOX stick.
func (s *Stick) Check() error {
	output, err := s.run("flash get " + SerialNumber)
	if err != nil {
		return err
	}
	if _, found := findValue(output, SerialNumber); !found {
		return ErrNotLEOX
	}
	return nil
}

func findValue(output, name string) (value string, found bool) {
	for line := range strings.Lines(output) {
		if value, found := strings.CutPrefix(strings.TrimSpace(line), name+"="); found {
			return value, true
		}
	}
	return "", false
}

// CheckValues returns an error if a setting cannot be written: the box did not
// give its value, or the value looks like something else than a value.
func CheckValues(settings []Setting) error {
	for _, setting := range settings {
		if setting.Value == "" {
			return fmt.Errorf("the box did not give the value of %s", setting.Name)
		}
		if !valuePattern.MatchString(setting.Value) {
			return fmt.Errorf("the value of %s has unexpected characters: %q", setting.Name, safetext.Clean(setting.Value))
		}
	}
	return nil
}

// Write stores the settings on the stick, and reads them again to be sure. They
// are used after a restart.
func (s *Stick) Write(settings []Setting) error {
	// Check everything first, so that the stick is not left half configured.
	if err := CheckValues(settings); err != nil {
		return err
	}
	for _, setting := range settings {
		if _, err := s.run("flash set " + setting.Name + " " + setting.Value); err != nil {
			return err
		}
		value, err := s.Read(setting.Name)
		if err != nil {
			return err
		}
		if !strings.EqualFold(value, setting.Value) {
			return fmt.Errorf("the stick did not store %s", setting.Name)
		}
	}
	return nil
}

// State is the state of the connection between the stick and Orange, from O1 to
// O7. It is empty if the stick does not give it.
type State string

// Accepted is the state of a stick that Orange accepts.
const Accepted State = "O5"

// State returns the state of the connection to Orange.
func (s *Stick) State() (State, error) {
	output, err := s.run("diag gpon get onu-state")
	if err != nil {
		return "", err
	}
	if match := statePattern.FindStringSubmatch(output); match != nil {
		return State(match[1]), nil
	}
	return "", nil
}

// OLTVendorID returns the vendor of the equipment of Orange. It may be empty, even
// when the connection works.
func (s *Stick) OLTVendorID() (string, error) {
	output, err := s.run("omcicli mib get 131")
	if err != nil {
		return "", err
	}
	if match := vendorPattern.FindStringSubmatch(output); match != nil {
		return strings.ToUpper(strings.TrimSpace(safetext.Clean(match[1]))), nil
	}
	return "", nil
}

// Reboot restarts the stick and closes the connection.
func (s *Stick) Reboot() error {
	defer s.Close()
	if err := s.telnet.sendLine("reboot"); err != nil {
		return fmt.Errorf("could not restart the stick: %w", err)
	}
	// Closing too early could stop the command: wait until the stick closes the
	// connection, or a few seconds.
	_, _ = s.telnet.readUntil(neverPattern, rebootGrace)
	return nil
}
