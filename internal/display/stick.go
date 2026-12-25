package display

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/Stoufiler/go-box/internal/safetext"
	"github.com/Stoufiler/go-box/internal/stick"
)

// states explains the states of the connection between a stick and Orange, and
// what to do when the stick stays in one of them: ITU-T G.984.3, section 10.
var states = map[stick.State]struct{ meaning, advice string }{
	"O1": {"no light from the fiber", `This is normal if the fiber is not in the stick yet. Otherwise, check the cable:
each plug must have the color of its socket, on the wall and on the stick. Push
the plugs until they click, and remove their caps.`},
	"O2": {"light found, waiting for Orange", adviceIdentity},
	"O3": {"Orange is identifying the stick", adviceIdentity},
	"O4": {"Orange is measuring the distance", "Wait a few minutes more: this state normally does not last."},
	"O5": {"Orange accepts the stick", ""},
	"O6": {"the signal was lost", "Check that the plugs are pushed until they click and that the cable is not bent."},
	"O7": {"Orange disabled the stick", "Turn off the box, unplug the stick for a minute, then plug it in again."},
}

const adviceIdentity = `Check that the box is turned off: Orange refuses two devices with the same
identity. Then check that the stick has the serial number of the box.`

// StickQuestion offers to configure the stick.
func StickQuestion(out io.Writer) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, "GO-BOX can configure a LEOX stick for you. It shows each change and asks before it writes.")
	fmt.Fprint(out, paint(out, styleStrong, "Do you want GO-BOX to configure the stick?")+" (y, or Enter to copy the commands yourself): ")
}

// StickWiring explains how to connect the stick before its configuration.
func StickWiring(out io.Writer, address string) {
	title(out, 1, stickTitle)
	fmt.Fprintln(out, "Leave the fiber in the box for now: the Internet keeps working.")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "  1. Plug the stick in the LAN SFP+ port of the UDM (port 11), without the fiber.")
	fmt.Fprintln(out, "  2. Put the port of the stick and the port of this computer on the same network:")
	fmt.Fprintln(out, "     steps 1 to 3 of "+paint(out, styleLink, guideURL))
	fmt.Fprintln(out)
	fmt.Fprintf(out, "⏳ Waiting for the stick at %s, for 10 minutes at most (Ctrl+C to stop)...\n", safetext.Clean(address))
}

// StickFound confirms the connection to the stick.
func StickFound(out io.Writer) {
	fmt.Fprintln(out, "✅ Connected to the stick")
}

// StickChanges prints what GO-BOX is about to write. The current values let the
// user go back.
func StickChanges(out io.Writer, settings []stick.Setting, current map[string]string) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Changes on the stick (keep a copy of the current values, to be able to go back):")
	fmt.Fprintln(out)
	for _, setting := range settings {
		value := safetext.Clean(current[setting.Name])
		if value == "" {
			value = "(empty)"
		}
		fmt.Fprintf(out, "%-14s : %s -> %s\n", setting.Name, value, paint(out, styleStrong, safetext.Clean(setting.Value)))
	}
	fmt.Fprintln(out)
	fmt.Fprint(out, paint(out, styleStrong, "Write these values on the stick?")+" (y, or Enter to stop): ")
}

// StickMissing tells which values cannot be written.
func StickMissing(out io.Writer, name string) {
	fmt.Fprintln(out, paint(out, styleWarning, "⚠️  "+name+" stays as it is: "+notReported))
}

// StickUpToDate tells that there is nothing to write.
func StickUpToDate(out io.Writer) {
	fmt.Fprintln(out, "✅ The stick already has the right values")
}

// StickWritten confirms the changes.
func StickWritten(out io.Writer) {
	fmt.Fprintln(out, "✅ Written and checked")
}

// StickFailed explains why GO-BOX cannot continue alone.
func StickFailed(out io.Writer, err error) {
	Error(out, err)
	fmt.Fprintln(out, "Here are the commands, to configure the stick yourself:")
}

// BeforeTheCut asks to prepare the router while the Internet still works.
func BeforeTheCut(out io.Writer) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, paint(out, styleWarning, "Do it now, while the Internet still works")+", and keep a copy of these values in a private file.")
	fmt.Fprint(out, paint(out, styleStrong, "Press Enter when it is done: "))
}

// MoveFiber explains how to move the fiber from the box to the stick.
func MoveFiber(out io.Writer, step int) {
	title(out, step, "Move the fiber to the stick")
	fmt.Fprintln(out, paint(out, styleWarning, "⚠️  The Internet stops now.")+" To get it back at any time, plug the fiber in the box and turn it on.")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "  1. Turn off the box.")
	fmt.Fprintln(out, "  2. Unplug the fiber from the box. Never look into the plug.")
	fmt.Fprintln(out, "  3. Plug the fiber in the stick, until it clicks. Leave the stick in port 11.")
	fmt.Fprintln(out)
	fmt.Fprint(out, paint(out, styleStrong, "Press Enter when it is done: "))
}

// StickRestart asks to wait during a restart of the stick.
func StickRestart(out io.Writer) {
	fmt.Fprintln(out, "\n⏳ Restarting the stick, this takes about 2 minutes. Do not unplug it...")
}

// StickState prints the state of the connection to Orange.
func StickState(out io.Writer, state stick.State) {
	description, known := states[state]
	switch {
	case state == stick.Accepted:
		fmt.Fprintf(out, "✅ %s: %s\n", state, description.meaning)
	case known:
		fmt.Fprintf(out, "⏳ %s: %s\n", state, description.meaning)
	default:
		fmt.Fprintln(out, paint(out, styleWarning, "⚠️  The stick does not give its state"))
	}
}

// StickAdvice explains what to do when Orange does not accept the stick.
func StickAdvice(out io.Writer, state stick.State) {
	advice := states[state].advice
	if advice == "" {
		advice = "Unplug the stick for a minute, then plug it in again."
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, paint(out, styleWarning, "⚠️  Orange does not accept the stick yet."))
	fmt.Fprintln(out, advice)
}

// WayBack explains how to use the box again.
func WayBack(out io.Writer) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, paint(out, styleWarning, "To get the Internet back:")+" plug the fiber in the box, turn it on and wait 10 minutes.")
	fmt.Fprintln(out, "The stick keeps its settings. Check it again at any time with "+paint(out, styleCopy, "GO-BOX stick"))
}

// TryAgainQuestion asks if GO-BOX must check the connection to Orange again.
func TryAgainQuestion(out io.Writer) {
	fmt.Fprintln(out)
	fmt.Fprint(out, paint(out, styleStrong, "Press Enter to check again")+", or type stop: ")
}

// OLTVendor prints the vendor of the equipment of Orange.
func OLTVendor(out io.Writer, vendorID string) {
	if vendorID == "" {
		vendorID = "unknown (this is not a problem)"
	}
	fmt.Fprintf(out, "Equipment of Orange (OltVendorId): %s\n", safetext.Clean(vendorID))
}

// MoveStick explains the last move, once the stick is accepted.
func MoveStick(out io.Writer, step int) {
	title(out, step, "Move the stick to the Internet port")
	fmt.Fprintln(out, "  1. Unplug the fiber from the stick.")
	fmt.Fprintln(out, "  2. Move the stick to the WAN SFP+ port of the UDM (port 10).")
	fmt.Fprintln(out, "  3. Plug the fiber in the stick again and wait 3 minutes.")
	fmt.Fprintln(out)
	fmt.Fprintf(out, "In UniFi Network, %s must display a public IP address.\n", paint(out, styleStrong, "Settings > Internet"))
	fmt.Fprintf(out, "No address? The speed of port 10 must be %s in UniFi: with GbE, the port is green but no data passes.\n", paint(out, styleStrong, "Auto"))
}

// StickStatus prints the state of a stick. It has no private data, because people
// share it to get help.
func StickStatus(out io.Writer, status stick.Status) {
	fmt.Fprintln(out)
	if status.Firmware != "" {
		fmt.Fprintf(out, "✅ Connected to %s (firmware %s)\n", safetext.Clean(status.Model), safetext.Clean(status.Firmware))
	}
	StickState(out, status.State)
	fmt.Fprintln(out)
	if status.ReceivedPower != "" {
		fmt.Fprintf(out, "%-14s : %s\n", "Received light", describePower(status.ReceivedPower))
	}
	if status.Temperature != "" {
		fmt.Fprintf(out, "%-14s : %s\n", "Temperature", describeTemperature(status.Temperature))
	}
	for _, setting := range status.Settings {
		value := safetext.Clean(setting.Value)
		switch {
		case value == "":
			value = "(empty)"
		case setting.Name == stick.SerialNumber:
			value = hideSerialNumber(value)
		}
		fmt.Fprintf(out, "%-14s : %s\n", setting.Name, value)
	}
	if status.State == stick.Accepted {
		fmt.Fprintln(out, "\nThe stick works. If there is no Internet, check the settings of UniFi and move the stick to port 10.")
	} else {
		StickAdvice(out, status.State)
	}
}

// StickTelnet tells if GO-BOX can configure the stick.
func StickTelnet(out io.Writer, err error) {
	fmt.Fprintln(out)
	if err == nil {
		fmt.Fprintln(out, "✅ GO-BOX can configure this stick")
		return
	}
	fmt.Fprintln(out, paint(out, styleWarning, "⚠️  GO-BOX cannot change the settings of this stick:")+" "+safetext.Clean(err.Error()))
}

// StickShare tells that the status has no private data.
func StickShare(out io.Writer) {
	fmt.Fprintln(out, "\nYou can share this result: the serial number is hidden.")
}

func describeTemperature(temperature string) string {
	const hottest = 70 // Limit of the usual SFP modules.
	number, _, _ := strings.Cut(temperature, " ")
	value, err := strconv.ParseFloat(number, 64)
	switch {
	case err != nil:
		return safetext.Clean(temperature)
	case value > hottest:
		return fmt.Sprintf("%.0f °C, too hot: give some air to the stick", value)
	default:
		return fmt.Sprintf("%.0f °C", value)
	}
}

// describePower explains the light received by a stick. The limits are the ones of
// the most common optics, B+: ITU-T G.984.2.
func describePower(power string) string {
	const weakest, strongest = -27, -8
	number, _, _ := strings.Cut(power, " ")
	value, err := strconv.ParseFloat(number, 64)
	switch {
	case err != nil:
		return safetext.Clean(power)
	case math.IsInf(value, -1):
		return "none"
	case value < weakest:
		return safetext.Clean(power) + ", too weak: check that the plugs are clean and pushed until they click"
	case value > strongest:
		return safetext.Clean(power) + ", too strong"
	default:
		return safetext.Clean(power) + ", good"
	}
}

// hideSerialNumber only keeps the vendor, which is the start of a serial number.
func hideSerialNumber(value string) string {
	const vendorLength = 4
	runes := []rune(value)
	return string(runes[:min(vendorLength, len(runes))]) + "********"
}
