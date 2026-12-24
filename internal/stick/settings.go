package stick

import (
	"github.com/Stoufiler/go-box/internal/box"
)

// Names of the settings that GO-BOX writes on a stick. They must stay in this
// list: a wrong LAN_SDS_MODE, for example, makes a stick unreachable.
const (
	SerialNumber     = "GPON_SN"
	VendorID         = "PON_VENDOR_ID"
	omccVersion      = "OMCC_VER"
	hardwareVersion  = "HW_HWVER"
	softwareVersion0 = "OMCI_SW_VER1"
	softwareVersion1 = "OMCI_SW_VER2"
	trafficMode      = "OMCI_TM_OPT"
	oltMode          = "OMCI_OLT_MODE"
)

// defaultOMCCVersion suits most of the vendors.
const defaultOMCCVersion = "128"

// omccVersions contains the OMCC_VER to use for each OltVendorId.
var omccVersions = map[string]string{
	"ALCL": "128",
	"HWTC": "136",
	"130":  "130", // Placeholder for your OLT Vendor ID
}

// Setting is a value stored on the stick.
type Setting struct {
	Name, Value string
}

// Identity returns the settings that let Orange recognize the stick as the box.
func Identity(ont box.ONT) []Setting {
	return []Setting{
		{SerialNumber, ont.SerialNumber},
		{VendorID, ont.VendorID},
	}
}

// OLTSettings are the settings that depend on the equipment of Orange, the OLT.
type OLTSettings struct {
	// KnownVendor is false when GO-BOX uses the most common values.
	KnownVendor bool
	Required    []Setting
	// IfNeeded only helps when the connection does not work without it.
	IfNeeded []Setting
}

// ForOLT returns the settings for an OltVendorId, which may be empty.
func ForOLT(vendorID string, ont box.ONT) OLTSettings {
	version, known := omccVersions[vendorID]
	if !known {
		version = defaultOMCCVersion
	}
	settings := OLTSettings{KnownVendor: known, Required: []Setting{{omccVersion, version}}}
	details := []Setting{
		{hardwareVersion, ont.HardwareVersion},
		{softwareVersion0, ont.SoftwareVersion0},
		{softwareVersion1, ont.SoftwareVersion1},
		{trafficMode, "0"},
		{oltMode, "1"},
	}
	if vendorID == "ALCL" {
		settings.Required = append(settings.Required, details...)
	} else {
		settings.IfNeeded = details
	}
	return settings
}
