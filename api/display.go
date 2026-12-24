package api

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const (
	notReported = "(not reported by the box)"
	separator   = "========================================="
)

var oltVendorIDMap = map[string]string{
	"HWTC": "136",
	"ALCL": "128",
	"130":  "130", // Placeholder for your OLT Vendor ID
}

// shellSafe matches the values that a shell does not interpret.
var shellSafe = regexp.MustCompile(`^[A-Za-z0-9._:/@%+=,-]+$`)

// DisplayConnection confirms the connection to the box. The device is optional.
func DisplayConnection(out io.Writer, name string, device *DeviceInfo) {
	if device != nil {
		if model := printable(device.Model); model != "" {
			name = model
		}
		if firmware := printable(device.Firmware); firmware != "" {
			name += " (firmware " + firmware + ")"
		}
	}
	fmt.Fprintf(out, "\n✅ Successfully connected to %s ! ✅\n", name)
}

// DisplayGponCommands prints the commands to run on the GPON SFP module. It asks
// for the OLT vendor ID, which is only known once the fiber is plugged into it.
func DisplayGponCommands(in io.Reader, out io.Writer, ont *OntInfo) {
	fmt.Fprintln(out, "\n============LEOX GPON COMMAND============")
	printFlashSet(out, "GPON_SN", ont.SerialNumber)
	printFlashSet(out, "PON_VENDOR_ID", ont.VendorID)
	fmt.Fprintln(out, "## Unplug fiber from Livebox and plug it into UDM and wait a minute ##")
	fmt.Fprintln(out, "Execute this command -> omcicli mib get 131")

	fmt.Fprint(out, "OLT VENDOR ID (HWTC, ALCL, ...) : ")
	scanner := bufio.NewScanner(in)
	if scanner.Scan() {
		printOMCC(out, strings.ToUpper(strings.TrimSpace(scanner.Text())), ont)
	} else {
		fmt.Fprintln(out)
	}
	fmt.Fprintln(out, separator)
}

func printOMCC(out io.Writer, oltVendorID string, ont *OntInfo) {
	id, ok := oltVendorIDMap[oltVendorID]
	if !ok {
		id = "128" // default value
		fmt.Fprintln(out, "Unknown OLT VENDOR ID, defaulting to 128")
	}
	fmt.Fprintln(out, "Execute this command -> flash set OMCC_VER "+id)

	if oltVendorID != "ALCL" {
		fmt.Fprintln(out, "## Only if the connection does not come up, also try these commands ##")
	}
	printFlashSet(out, "HW_HWVER", ont.HardwareVersion)
	printFlashSet(out, "OMCI_SW_VER1", ont.ONTSoftwareVersion0)
	printFlashSet(out, "OMCI_SW_VER2", ont.ONTSoftwareVersion1)
	printFlashSet(out, "OMCI_TM_OPT", "0")
	printFlashSet(out, "OMCI_OLT_MODE", "1")
}

// DisplayUDMInfos prints the settings of the WAN interface of the UDM.
func DisplayUDMInfos(out io.Writer, vlanID int, macAddress string, dhcp *DHCPInfo) {
	fmt.Fprintln(out, "\n===========UDM PRO SE SETTINGS===========")
	fmt.Fprintln(out, "NAME              : LEOX GPON")
	fmt.Fprintln(out, "VLAN ID           : "+vlanText(vlanID))
	fmt.Fprintln(out, "MAC Address Clone : "+valueText(macAddress))
	fmt.Fprintln(out, "DHCP OPTION 60    : "+valueText(dhcp.Option60))
	fmt.Fprintln(out, "DHCP OPTION 77    : "+valueText(dhcp.Option77))
	fmt.Fprintln(out, "DHCP OPTION 90    : "+valueText(dhcp.Option90))
	fmt.Fprintln(out, "DHCP CoS          : 6 (Requires Network App 7.4.X or later)")
	fmt.Fprintln(out, separator)
}

// DisplayFunboxInfos prints the settings of the WAN interface of the UDM for a
// Funbox, which uses PPPoE.
func DisplayFunboxInfos(out io.Writer, vlanID int, ppp *PPPInfo) {
	password := printable(ppp.Password)
	if password == "" {
		password = notReported + " https://www.orange.pl/moj-orange -> Ustawienia -> Zabezpieczenia -> Hasło do Neostrady -> Zmień hasło"
	}

	fmt.Fprintln(out, "\n===========UDM PRO SE SETTINGS===========")
	fmt.Fprintln(out, "PPPoE Username : "+valueText(ppp.Username))
	fmt.Fprintln(out, "PPPoE Password : "+password)
	fmt.Fprintln(out, "VLAN ID        : "+vlanText(vlanID))
	fmt.Fprintln(out, separator)
}

// printFlashSet prints a command that will be pasted in the root shell of the
// GPON module. The value comes from the box, so it is quoted if needed.
func printFlashSet(out io.Writer, name, value string) {
	value = printable(value)
	if value == "" {
		fmt.Fprintf(out, "# %s: %s\n", name, notReported)
		return
	}
	fmt.Fprintf(out, "flash set %s %s\n", name, shellQuote(value))
}

func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// printable removes the characters that could be interpreted by the terminal.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s)
}

func valueText(s string) string {
	if s = printable(s); s != "" {
		return s
	}
	return notReported
}

func vlanText(id int) string {
	if id <= 0 {
		return notReported
	}
	return strconv.Itoa(id)
}

// ErrorText returns the text of an error on a single line. It may contain a
// description sent by the box, so it is cleaned like any other value.
func ErrorText(err error) string {
	return printable(strings.ReplaceAll(err.Error(), "\n", "; "))
}
