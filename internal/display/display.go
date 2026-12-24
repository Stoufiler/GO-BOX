// Package display prints the instructions for the user.
package display

import (
	"fmt"
	"io"
	"strconv"

	"github.com/Stoufiler/go-box/internal/box"
	"github.com/Stoufiler/go-box/internal/safetext"
)

const (
	guideURL    = "https://stoufiler.github.io/isp/bypass-livebox/"
	notReported = "(not given by the box)"
	colorLegend = "👉 What you have to copy is in green."

	// defaultOMCCVersion suits most of the vendors.
	defaultOMCCVersion = "128"
)

// omccVersions contains the OMCC_VER to use for each OltVendorId.
var omccVersions = map[string]string{
	"ALCL": "128",
	"HWTC": "136",
	"130":  "130", // Placeholder for your OLT Vendor ID
}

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
	title(out, "1. Configure the GPON stick")
	fmt.Fprintln(out, paint(out, styleWarning, "⚠️  This box has no built-in fiber modem (ONT), so GO-BOX cannot give you the commands."))
}

// ONTCommands prints the commands that give the identity of the box to the GPON
// stick.
func ONTCommands(out io.Writer, ont box.ONT) {
	title(out, "1. Configure the GPON stick")
	fmt.Fprintf(out, "Connect to the stick (%s) and paste these lines:\n", paint(out, styleCopy, "telnet 192.168.100.1"))
	fmt.Fprintln(out)
	flashSet(out, "GPON_SN", ont.SerialNumber)
	flashSet(out, "PON_VENDOR_ID", ont.VendorID)
}

// OLTQuestion explains how to find the OltVendorId and asks for it.
func OLTQuestion(out io.Writer) {
	title(out, "2. Identify the equipment of Orange (OLT)")
	fmt.Fprintln(out, "Move the fiber from the box to the stick and wait a minute.")
	fmt.Fprintln(out, "Then run this on the stick:")
	fmt.Fprintln(out)
	fmt.Fprintln(out, paint(out, styleCopy, "omcicli mib get 131"))
	fmt.Fprintln(out)
	fmt.Fprint(out, paint(out, styleStrong, "Which OltVendorId does it display?")+" (ALCL, HWTC... or Enter if you do not know): ")
}

// OLTCommands prints the commands that depend on the equipment of Orange.
func OLTCommands(out io.Writer, oltVendorID string, ont box.ONT) {
	omccVersion, known := omccVersions[oltVendorID]
	fmt.Fprintln(out)
	if known {
		fmt.Fprintln(out, "Paste this on the stick:")
	} else {
		omccVersion = defaultOMCCVersion
		fmt.Fprintln(out, paint(out, styleWarning, "GO-BOX does not know this vendor.")+" Paste this on the stick, it is the most common value:")
	}
	fmt.Fprintln(out)
	flashSet(out, "OMCC_VER", omccVersion)

	if oltVendorID != "ALCL" {
		fmt.Fprintln(out)
		fmt.Fprintln(out, paint(out, styleWarning, "Only if the connection does not work at the end")+", also paste these lines:")
		fmt.Fprintln(out)
	}
	flashSet(out, "HW_HWVER", ont.HardwareVersion)
	flashSet(out, "OMCI_SW_VER1", ont.SoftwareVersion0)
	flashSet(out, "OMCI_SW_VER2", ont.SoftwareVersion1)
	flashSet(out, "OMCI_TM_OPT", "0")
	flashSet(out, "OMCI_OLT_MODE", "1")
}

// LiveboxWAN prints the settings to copy in the router to replace a Livebox.
func LiveboxWAN(out io.Writer, wan box.LiveboxWAN) {
	routerTitle(out)
	setting(out, "VLAN ID", vlan(wan.VLANID))
	setting(out, "MAC Address Clone", wan.MACAddress)
	setting(out, "IPv4 Connection", "DHCP")
	setting(out, "DHCP Client Option 60", wan.DHCP.VendorClass)
	setting(out, "DHCP Client Option 77", wan.DHCP.UserClass)
	setting(out, "DHCP Client Option 90", wan.DHCP.Authentication)
	setting(out, "DHCP CoS", "6")

	dhcpv6 := wan.DHCPv6()
	title(out, "4. Optional: add IPv6")
	fmt.Fprintln(out, paint(out, styleWarning, "Only once the Internet connection works")+", and with UniFi OS 4.4 or later, copy these values:")
	fmt.Fprintln(out)
	setting(out, "IPv6 Connection", "DHCPv6")
	setting(out, "DHCP Client Option 1", dhcpv6.ClientID)
	setting(out, "DHCP Client Option 11", dhcpv6.Authentication)
	setting(out, "DHCP Client Option 15", dhcpv6.UserClass)
	setting(out, "DHCP Client Option 16", dhcpv6.VendorClass)
	setting(out, "DHCPv6 CoS", "6")
	setting(out, "Prefix Delegation Size", "56")
	conclusion(out)
}

// FunboxWAN prints the settings to copy in the router to replace a Funbox.
func FunboxWAN(out io.Writer, wan box.FunboxWAN) {
	routerTitle(out)
	setting(out, "VLAN ID", vlan(wan.VLANID))
	setting(out, "IPv4 Connection", "PPPoE")
	setting(out, "PPPoE Username", wan.PPPoE.Username)
	setting(out, "PPPoE Password", wan.PPPoE.Password)
	if wan.PPPoE.Password == "" {
		fmt.Fprintln(out, "To get a password: https://www.orange.pl/moj-orange -> Ustawienia -> Zabezpieczenia -> Hasło do Neostrady -> Zmień hasło")
	}
	conclusion(out)
}

func title(out io.Writer, text string) {
	fmt.Fprintf(out, "\n%s\n", paint(out, styleTitle, "===== "+text+" ====="))
}

func routerTitle(out io.Writer) {
	title(out, "3. Configure the UDM PRO SE")
	fmt.Fprintf(out, "In UniFi Network, open %s and choose the connection of the stick.\n", paint(out, styleStrong, "Settings > Internet"))
	fmt.Fprintf(out, "Set %s to %s, then copy these values:\n", paint(out, styleStrong, "Advanced"), paint(out, styleStrong, "Manual"))
	fmt.Fprintln(out)
	setting(out, "Name", "LEOX GPON")
}

func conclusion(out io.Writer) {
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

// flashSet prints a command to paste in the root shell of the GPON stick. The
// value may come from the box, so it is quoted if needed.
func flashSet(out io.Writer, name, value string) {
	if safetext.Clean(value) == "" {
		fmt.Fprintln(out, paint(out, styleWarning, "# "+name+": "+notReported))
		return
	}
	fmt.Fprintln(out, paint(out, styleCopy, "flash set "+name+" "+safetext.ShellQuote(value)))
}

func vlan(id int) string {
	if id <= 0 {
		return ""
	}
	return strconv.Itoa(id)
}
