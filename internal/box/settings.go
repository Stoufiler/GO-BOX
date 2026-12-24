package box

import (
	"context"
	"fmt"

	"github.com/Tomy2e/livebox-api-client/api/request"
)

// Device describes the box.
type Device struct {
	Model    string `json:"ProductClass"`
	Firmware string `json:"SoftwareVersion"`
}

// ONT is the identity of the fiber modem of the box. The GPON stick must present
// the same one.
type ONT struct {
	SerialNumber     string `json:"SerialNumber"`
	VendorID         string `json:"VendorId"`
	HardwareVersion  string `json:"HardwareVersion"`
	SoftwareVersion0 string `json:"ONTSoftwareVersion0"`
	SoftwareVersion1 string `json:"ONTSoftwareVersion1"`
}

// LiveboxWAN contains the settings of the Internet connection of a Livebox.
type LiveboxWAN struct {
	VLANID     int
	MACAddress string
	DHCP       DHCPOptions
}

// FunboxWAN contains the settings of the Internet connection of a Funbox.
type FunboxWAN struct {
	VLANID int
	PPPoE  PPPoE
}

// PPPoE contains the credentials of a PPPoE connection.
type PPPoE struct {
	Username string `json:"Username"`
	Password string `json:"Password"`
}

// statusResponse is the usual shape of the responses of the box.
type statusResponse[T any] struct {
	Status T `json:"status"`
}

// Device reads the model and the firmware of the box.
func (c *Client) Device(ctx context.Context) (Device, error) {
	response, err := call[statusResponse[Device]](ctx, c, "DeviceInfo", "get", nil)
	if err != nil {
		return Device{}, fmt.Errorf("could not read the model of the box: %w", err)
	}
	return response.Status, nil
}

// ONT reads the identity of the fiber modem. It returns ErrNoONT if the box does
// not have one.
func (c *Client) ONT(ctx context.Context) (ONT, error) {
	type mibs struct {
		GPON struct {
			ONT ONT `json:"veip0"`
		} `json:"gpon"`
	}
	response, err := call[statusResponse[mibs]](ctx, c, "NeMo.Intf.veip0", "getMIBs", request.Parameters{"mibs": "gpon"})
	if isObjectNotFound(err) {
		return ONT{}, ErrNoONT
	}
	if err != nil {
		return ONT{}, fmt.Errorf("could not read the identity of the fiber modem: %w", err)
	}

	ont := response.Status.GPON.ONT
	if ont.VendorID == "" && len(ont.SerialNumber) >= 4 {
		// A GPON serial number starts with the vendor ID.
		ont.VendorID = ont.SerialNumber[:4]
	}
	return ont, nil
}

// LiveboxWAN reads the Internet settings of a Livebox, which uses DHCP.
func (c *Client) LiveboxWAN(ctx context.Context) (LiveboxWAN, error) {
	vlanID, err := c.vlanID(ctx)
	if err != nil {
		return LiveboxWAN{}, err
	}
	macAddress, err := c.macAddress(ctx)
	if err != nil {
		return LiveboxWAN{}, err
	}
	dhcp, err := c.dhcpOptions(ctx)
	if err != nil {
		return LiveboxWAN{}, err
	}
	return LiveboxWAN{VLANID: vlanID, MACAddress: macAddress, DHCP: dhcp}, nil
}

// FunboxWAN reads the Internet settings of a Funbox, which uses PPPoE.
func (c *Client) FunboxWAN(ctx context.Context) (FunboxWAN, error) {
	vlanID, err := c.vlanID(ctx)
	if err != nil {
		return FunboxWAN{}, err
	}
	// The "ppp" MIB contains the same credentials, but without the password.
	response, err := call[statusResponse[PPPoE]](ctx, c, "NMC", "get", nil)
	if err != nil {
		return FunboxWAN{}, fmt.Errorf("could not read the PPPoE credentials: %w", err)
	}
	return FunboxWAN{VLANID: vlanID, PPPoE: response.Status}, nil
}

func (c *Client) vlanID(ctx context.Context) (int, error) {
	response, err := call[statusResponse[int]](ctx, c, "NeMo.Intf.data", "getFirstParameter", request.Parameters{"name": "VLANID"})
	if err != nil {
		return 0, fmt.Errorf("could not read the VLAN ID: %w", err)
	}
	return response.Status, nil
}

func (c *Client) macAddress(ctx context.Context) (string, error) {
	type wanStatus struct {
		Data struct {
			MACAddress string `json:"MACAddress"`
		} `json:"data"`
	}
	response, err := call[wanStatus](ctx, c, "NMC", "getWANStatus", nil)
	if err != nil {
		return "", fmt.Errorf("could not read the MAC address: %w", err)
	}
	return response.Data.MACAddress, nil
}
