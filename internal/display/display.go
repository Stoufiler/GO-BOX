// Package display prints the instructions for the user.
package display

import (
	"fmt"
	"io"
	"strconv"

	"github.com/Stoufiler/go-box/internal/box"
	"github.com/Stoufiler/go-box/internal/safetext"
	"github.com/Stoufiler/go-box/internal/stick"
)

const (
	guideURL    = "https://stoufiler.github.io/isp/bypass-livebox/"
	notReported = "(not given by the box)"
	stickTitle  = "Configure the GPON stick"
	colorLegend = "👉 What you have to copy is in green."
)

// PasswordQuestion asks for the password of the box.
func PasswordQuestion(out io.Writer, address string) {
	fmt.Fprintf(out, "%s %s (hidden while you type): ", paint(out, styleStrong, "Password of the box"), safetext.Clean(address))
}

// Reading asks to wait: a box may need several seconds to answer.
func Reading(out io.Writer) {
	fmt.Fprintln(out, "\n⏳ Reading the settings of the box, please wait...")
}

// Error prints an error, which may contain a text sent by the box.
func Error(out io.Writer, err error) {
	fmt.Fprintf(out, "\n%s\n", paint(out, styleError, "❌ "+safetext.Clean(err.Error())))
}

// Connected confirms the connection to the box.
func Connected(out io.Writer, device box.Device) {
	name := safetext.Clean(device.Model)
	if name == "" {
		name = "the box"
	}
	if firmware := safetext.Clean(device.Firmware); firmware != "" {
		name += " (firmware " + firmware + ")"
	}
	fmt.Fprintf(out, "\n✅ Connected to %s\n", name)
	if hasColors(out) {
		fmt.Fprintln(out, paint(out, styleCopy, colorLegend))
	}
}

// NoONT explains why there are no commands for the GPON stick.
func NoONT(out io.Writer) {
	title(out, 1, stickTitle)
	fmt.Fprintln(out, paint(out, styleWarning, "⚠️  This box has no built-in fiber modem (ONT), so GO-BOX cannot give you the commands."))
}

// ONTCommands prints the commands that give the identity of the box to the GPON
// stick.
func ONTCommands(out io.Writer, ont box.ONT) {
	title(out, 1, stickTitle)
	fmt.Fprintf(out, "Connect to the stick (%s) and paste these lines:\n", paint(out, styleCopy, "telnet "+stick.DefaultAddress))
	fmt.Fprintln(out)
	flashSet(out, stick.Identity(ont))
}

// OLTQuestion explains how to find the OltVendorId and asks for it.
func OLTQuestion(out io.Writer) {
	title(out, 2, "Identify the equipment of Orange (OLT)")
	fmt.Fprintln(out, "Move the fiber from the box to the stick and wait a minute.")
	fmt.Fprintln(out, "Then run this on the stick:")
	fmt.Fprintln(out)
	fmt.Fprintln(out, paint(out, styleCopy, "omcicli mib get 131"))
	fmt.Fprintln(out)
	fmt.Fprint(out, paint(out, styleStrong, "Which OltVendorId does it display?")+" (ALCL, HWTC... or Enter if you do not know): ")
}

// OLTCommands prints the commands that depend on the equipment of Orange.
func OLTCommands(out io.Writer, oltVendorID string, ont box.ONT) {
	settings := stick.ForOLT(oltVendorID, ont)
	fmt.Fprintln(out)
	if settings.KnownVendor {
		fmt.Fprintln(out, "Paste this on the stick:")
	} else {
		fmt.Fprintln(out, paint(out, styleWarning, "GO-BOX does not know this vendor.")+" Paste this on the stick, it is the most common value:")
	}
	fmt.Fprintln(out)
	flashSet(out, settings.Required)
	IfNeeded(out, settings.IfNeeded)
}

// IfNeeded prints the commands that only help some users.
func IfNeeded(out io.Writer, settings []stick.Setting) {
	if len(settings) == 0 {
		return
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, paint(out, styleWarning, "Only if the connection does not work at the end")+", also paste these lines:")
	fmt.Fprintln(out)
	flashSet(out, settings)
}

// LiveboxWAN prints the settings to copy in the router to replace a Livebox.
func LiveboxWAN(out io.Writer, step int, wan box.LiveboxWAN) {
	routerTitle(out, step)
	setting(out, "VLAN ID", vlan(wan.VLANID))
	setting(out, "MAC Address Clone", wan.MACAddress)
	setting(out, "IPv4 Connection", "DHCP")
	setting(out, "DHCP Client Option 60", wan.DHCP.VendorClass)
	setting(out, "DHCP Client Option 77", wan.DHCP.UserClass)
	setting(out, "DHCP Client Option 90", wan.DHCP.Authentication)
	setting(out, "DHCP CoS", "6")
}

// LiveboxIPv6 prints the settings to add for IPv6.
func LiveboxIPv6(out io.Writer, step int, wan box.LiveboxWAN) {
	dhcpv6 := wan.DHCPv6()
	title(out, step, "Optional: add IPv6")
	fmt.Fprintln(out, paint(out, styleWarning, "Only once the Internet connection works")+", and with UniFi OS 4.4 or later, copy these values:")
	fmt.Fprintln(out)
	setting(out, "IPv6 Connection", "DHCPv6")
	setting(out, "DHCP Client Option 1", dhcpv6.ClientID)
	setting(out, "DHCP Client Option 11", dhcpv6.Authentication)
	setting(out, "DHCP Client Option 15", dhcpv6.UserClass)
	setting(out, "DHCP Client Option 16", dhcpv6.VendorClass)
	setting(out, "DHCPv6 CoS", "6")
	setting(out, "Prefix Delegation Size", "56")
}

// FunboxWAN prints the settings to copy in the router to replace a Funbox.
func FunboxWAN(out io.Writer, step int, wan box.FunboxWAN) {
	routerTitle(out, step)
	setting(out, "VLAN ID", vlan(wan.VLANID))
	setting(out, "IPv4 Connection", "PPPoE")
	setting(out, "PPPoE Username", wan.PPPoE.Username)
	setting(out, "PPPoE Password", wan.PPPoE.Password)
	if wan.PPPoE.Password == "" {
		fmt.Fprintln(out, "To get a password: https://www.orange.pl/moj-orange -> Ustawienia -> Zabezpieczenia -> Hasło do Neostrady -> Zmień hasło")
	}
}

func title(out io.Writer, step int, text string) {
	fmt.Fprintf(out, "\n%s\n", paint(out, styleTitle, fmt.Sprintf("===== %d. %s =====", step, text)))
}

func routerTitle(out io.Writer, step int) {
	title(out, step, "Configure the UDM PRO SE")
	fmt.Fprintf(out, "In UniFi Network, open %s and choose the connection of the stick.\n", paint(out, styleStrong, "Settings > Internet"))
	fmt.Fprintf(out, "Set %s to %s, then copy these values:\n", paint(out, styleStrong, "Advanced"), paint(out, styleStrong, "Manual"))
	fmt.Fprintln(out)
	setting(out, "Name", "LEOX GPON")
}

// Conclusion prints what to know at the end.
func Conclusion(out io.Writer) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, paint(out, styleWarning, "🔒 Keep these values private: they identify your Internet connection."))
	fmt.Fprintln(out, "📖 Step-by-step guide: "+paint(out, styleLink, guideURL))
}

// setting prints a value to copy by hand.
func setting(out io.Writer, name, value string) {
	style := styleCopy
	if value = safetext.Clean(value); value == "" {
		style, value = styleWarning, notReported
	}
	fmt.Fprintf(out, "%-22s : %s\n", name, paint(out, style, value))
}

// flashSet prints the commands to paste in the root shell of the GPON stick. The
// values may come from the box, so they are quoted if needed.
func flashSet(out io.Writer, settings []stick.Setting) {
	for _, setting := range settings {
		if safetext.Clean(setting.Value) == "" {
			fmt.Fprintln(out, paint(out, styleWarning, "# "+setting.Name+": "+notReported))
			continue
		}
		fmt.Fprintln(out, paint(out, styleCopy, "flash set "+setting.Name+" "+safetext.ShellQuote(setting.Value)))
	}
}

func vlan(id int) string {
	if id <= 0 {
		return ""
	}
	return strconv.Itoa(id)
}
