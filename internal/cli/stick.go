package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Stoufiler/go-box/internal/box"
	"github.com/Stoufiler/go-box/internal/display"
	"github.com/Stoufiler/go-box/internal/stick"
	"github.com/urfave/cli/v3"
)

// stickTiming is only changed by the tests.
var stickTiming = stick.DefaultTiming

// errDeclined is returned when the user prefers to configure the stick alone.
var errDeclined = errors.New("declined by the user")

// user is the conversation with the person who runs GO-BOX.
type user struct {
	in  *bufio.Reader
	out io.Writer
}

// answer reads a line. There is none left when GO-BOX does not run in a terminal.
func (u user) answer() (text string, ok bool) {
	line, err := u.in.ReadString('\n')
	return strings.TrimSpace(line), err == nil || line != ""
}

func (u user) accepts() bool {
	text, _ := u.answer()
	return strings.EqualFold(text, "y") || strings.EqualFold(text, "yes")
}

func stickCommand() *cli.Command {
	return &cli.Command{
		Name:  "stick",
		Usage: "check if Orange accepts the GPON stick, without changing it",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return showStick(ctx, display.WithColors(cmd.Root().Writer), cmd.String(flagStickIP))
		},
	}
}

// showStick displays what the web pages of the stick say, then what is only in
// telnet. One of them is enough: the stick sometimes refuses telnet.
func showStick(ctx context.Context, out io.Writer, address string) error {
	status, webErr := stick.ReadStatus(ctx, address)
	vendorID, telnetErr := "", error(nil)
	device, err := stick.Dial(ctx, address)
	if err == nil {
		defer device.Close()
		vendorID, telnetErr = readStick(device, &status, webErr != nil)
	} else {
		telnetErr = err
	}
	if telnetErr != nil {
		telnetErr = explainStickError(telnetErr, address)
	}
	if webErr != nil && telnetErr != nil {
		return telnetErr
	}

	display.StickStatus(out, status)
	if status.State == stick.Accepted && telnetErr == nil {
		display.OLTVendor(out, vendorID)
	}
	display.StickTelnet(out, telnetErr)
	display.StickShare(out)
	return nil
}

// readStick reads the vendor of the equipment of Orange, and the rest of the status
// if the web pages did not give it.
func readStick(device *stick.Stick, status *stick.Status, complete bool) (vendorID string, err error) {
	if err := device.Check(); err != nil {
		return "", err
	}
	if complete {
		if status.State, err = device.State(); err != nil {
			return "", err
		}
		if status.Settings, err = device.Settings(); err != nil {
			return "", err
		}
	}
	return device.OLTVendorID()
}

// installation replaces a box by a stick, step by step.
type installation struct {
	user
	address string
	ont     box.ONT
	// displayRouter prints the settings of the router.
	displayRouter func(out io.Writer, step int)
	device        *stick.Stick
}

// run configures the stick and returns the number of the next step. After an error,
// the user continues with the commands to copy.
func (i *installation) run(ctx context.Context) (nextStep int, err error) {
	defer func() {
		if i.device != nil {
			i.device.Close()
		}
	}()

	identity := stick.Identity(i.ont)
	if err := stick.CheckValues(identity); err != nil {
		return 0, err
	}
	display.StickWiring(i.out, i.address)
	if i.device, err = stick.Wait(ctx, i.address, stickTiming); err != nil {
		return 0, explainStickError(err, i.address)
	}
	display.StickFound(i.out)
	if _, err := i.write(identity); err != nil {
		return 0, err
	}

	// The settings of the router come before the cut: if GO-BOX stops after it, they
	// cannot be read again.
	i.displayRouter(i.out, 2)
	display.BeforeTheCut(i.out)
	if _, ok := i.answer(); !ok {
		return 0, errDeclined
	}
	display.MoveFiber(i.out, 3)
	if _, ok := i.answer(); !ok {
		return 0, errDeclined
	}

	accepted, err := i.connectToOrange(ctx)
	if err != nil {
		return 0, err
	}
	if !accepted {
		display.WayBack(i.out)
		display.OLTCommands(i.out, "", i.ont)
		return 4, nil
	}
	if accepted, err = i.adaptToOLT(ctx); err != nil {
		return 0, err
	}
	if !accepted {
		display.WayBack(i.out)
		return 4, nil
	}
	display.MoveStick(i.out, 4)
	return 5, nil
}

// write writes the settings that are different, if the user accepts.
func (i *installation) write(settings []stick.Setting) (changed bool, err error) {
	current := map[string]string{}
	var changes []stick.Setting
	for _, setting := range settings {
		if setting.Value == "" {
			display.StickMissing(i.out, setting.Name)
			continue
		}
		value, err := i.device.Read(setting.Name)
		if err != nil {
			return false, explainStickError(err, i.address)
		}
		if value != setting.Value {
			current[setting.Name] = value
			changes = append(changes, setting)
		}
	}
	if len(changes) == 0 {
		display.StickUpToDate(i.out)
		return false, nil
	}
	if err := stick.CheckValues(changes); err != nil {
		return false, err
	}

	display.StickChanges(i.out, changes, current)
	if !i.accepts() {
		return false, errDeclined
	}
	if err := i.device.Write(changes); err != nil {
		return false, explainStickError(err, i.address)
	}
	display.StickWritten(i.out)
	return true, nil
}

// connectToOrange restarts the stick until Orange accepts it or the user stops.
func (i *installation) connectToOrange(ctx context.Context) (accepted bool, err error) {
	for {
		display.StickRestart(i.out)
		if i.device, err = stick.Restart(ctx, i.device, i.address, stickTiming); err != nil {
			return false, explainStickError(err, i.address)
		}
		state, err := i.device.WaitAccepted(ctx, stickTiming, func(state stick.State) { display.StickState(i.out, state) })
		if err != nil {
			return false, explainStickError(err, i.address)
		}
		if state == stick.Accepted {
			return true, nil
		}
		display.StickAdvice(i.out, state)
		display.TryAgainQuestion(i.out)
		if text, ok := i.answer(); !ok || strings.EqualFold(text, "stop") {
			return false, nil
		}
	}
}

// adaptToOLT writes the settings that depend on the equipment of Orange. The stick
// is already accepted, so a refusal of the user is not a failure.
func (i *installation) adaptToOLT(ctx context.Context) (accepted bool, err error) {
	vendorID, err := i.device.OLTVendorID()
	if err != nil {
		return false, explainStickError(err, i.address)
	}
	display.OLTVendor(i.out, vendorID)

	settings := stick.ForOLT(vendorID, i.ont)
	if vendorID == "" {
		// The complete identity helps in this case:
		// https://github.com/Stoufiler/GO-BOX/issues/24
		settings.Required = append(settings.Required, settings.IfNeeded...)
		settings.IfNeeded = nil
	}
	changed, err := i.write(settings.Required)
	switch {
	case errors.Is(err, errDeclined):
		display.OLTCommands(i.out, vendorID, i.ont)
		return true, nil
	case err != nil:
		return false, err
	}
	if changed {
		if accepted, err := i.connectToOrange(ctx); err != nil || !accepted {
			return false, err
		}
	}
	display.IfNeeded(i.out, settings.IfNeeded)
	return true, nil
}

// explainStickError tells the user what to do when the stick does not answer.
func explainStickError(err error, address string) error {
	switch {
	case errors.Is(err, stick.ErrNoAnswer):
		return fmt.Errorf("no answer from the stick at %s: check that it is in port 11 for more than a minute, and that this computer is on the same network, or give its address with --%s (details: %w)", address, flagStickIP, err)
	case errors.Is(err, stick.ErrBusy):
		return fmt.Errorf("the stick at %s keeps an old telnet session: close the other telnet windows or, if there are none, unplug the stick for 10 seconds, plug it back in, wait 2 minutes, and try again", address)
	case errors.Is(err, stick.ErrTelnetClosed):
		return fmt.Errorf("the stick at %s refuses telnet: if it started more than 2 minutes ago, install the firmware of the guide (step 4), then try again", address)
	default:
		return err
	}
}
