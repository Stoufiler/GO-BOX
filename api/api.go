package api

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/Tomy2e/livebox-api-client"
	"github.com/Tomy2e/livebox-api-client/api/request"
	"github.com/Tomy2e/livebox-api-client/api/response"
)

// objectNotFoundErrorCode is returned by the box when the requested object does
// not exist on this model.
const objectNotFoundErrorCode response.ErrorCode = 196618

// ErrNoOnt is returned when the box has no built-in ONT.
var ErrNoOnt = errors.New("this box has no built-in ONT")

// GetDeviceInfo fetches the model and the firmware version of the box.
func GetDeviceInfo(ctx context.Context, client *livebox.Client) (*DeviceInfo, error) {
	var device deviceResponse
	if err := client.Request(ctx, request.New("DeviceInfo", "get", nil), &device); err != nil {
		return nil, fmt.Errorf("could not get device infos: %w", err)
	}
	return &device.Status, nil
}

// GetPPPInfos fetches the PPPoE credentials. They come from "NMC.get" because the
// "ppp" MIB does not contain the password.
func GetPPPInfos(ctx context.Context, client *livebox.Client) (*PPPInfo, error) {
	var ppp pppResponse
	if err := client.Request(ctx, request.New("NMC", "get", nil), &ppp); err != nil {
		return nil, fmt.Errorf("could not get PPP infos: %w", err)
	}
	return &ppp.Status, nil
}

// GetOntInfos fetches ONT information from the box. It returns ErrNoOnt if the
// box does not have one.
func GetOntInfos(ctx context.Context, client *livebox.Client) (*OntInfo, error) {
	var ont ontResponse
	if err := client.Request(ctx, request.New("NeMo.Intf.veip0", "getMIBs", request.Parameters{"mibs": "gpon"}), &ont); err != nil {
		if isObjectNotFound(err) {
			return nil, ErrNoOnt
		}
		return nil, fmt.Errorf("could not get ONT infos: %w", err)
	}

	info := ont.Status.Gpon.Veip0
	if info.VendorID == "" && len(info.SerialNumber) >= 4 {
		// The first 4 characters of a GPON serial number are the vendor ID.
		info.VendorID = info.SerialNumber[:4]
	}
	return &info, nil
}

// GetMacAddress fetches the WAN MAC address of the box.
func GetMacAddress(ctx context.Context, client *livebox.Client) (string, error) {
	var mac macAddressResponse
	if err := client.Request(ctx, request.New("NMC", "getWANStatus", nil), &mac); err != nil {
		return "", fmt.Errorf("could not get MAC address: %w", err)
	}
	return mac.Data.MACAddress, nil
}

// GetInternetVlan fetches the VLAN ID for the internet connection.
func GetInternetVlan(ctx context.Context, client *livebox.Client) (int, error) {
	var vlan vlanResponse
	if err := client.Request(ctx, request.New("NeMo.Intf.data", "getFirstParameter", request.Parameters{"name": "VLANID"}), &vlan); err != nil {
		return 0, fmt.Errorf("could not get internet vlan: %w", err)
	}
	return vlan.Status, nil
}

// GetDHCPInfos fetches the DHCP options sent by the box.
func GetDHCPInfos(ctx context.Context, client *livebox.Client) (*DHCPInfo, error) {
	var dhcp dhcpResponse
	if err := client.Request(ctx, request.New("NeMo.Intf.data", "getMIBs", request.Parameters{"mibs": "dhcp"}), &dhcp); err != nil {
		return nil, fmt.Errorf("could not get DHCP infos: %w", err)
	}
	options := dhcp.Status.Dhcp.DhcpData.SentOption

	option60, err := hex.DecodeString(options.Num60.Value)
	if err != nil {
		return nil, fmt.Errorf("could not decode option 60: %w", err)
	}

	option77, err := hex.DecodeString(options.Num77.Value)
	if err != nil {
		return nil, fmt.Errorf("could not decode option 77: %w", err)
	}

	option90, err := formatHexBytes(options.Num90.Value)
	if err != nil {
		return nil, fmt.Errorf("could not decode option 90: %w", err)
	}

	return &DHCPInfo{
		Option60: string(option60),
		Option77: decodeUserClass(option77),
		Option90: option90,
	}, nil
}

// decodeUserClass extracts the user class from the DHCP option 77. As per RFC
// 3004, it is preceded by a byte that contains its length. That byte is often
// printable: "+" (43) for "FSVDSL_livebox.Internet.softathome.Livebox5", "2" (50)
// for "FSVDSL_livebox.Internet.softathome.LiveboxNautilus".
func decodeUserClass(option []byte) string {
	if len(option) > 1 {
		if length := int(option[0]); length > 0 && length < len(option) {
			return string(option[1 : 1+length])
		}
	}
	return string(option)
}

// formatHexBytes separates each byte of a hexadecimal string with a colon.
func formatHexBytes(s string) (string, error) {
	if _, err := hex.DecodeString(s); err != nil {
		return "", err
	}

	var b strings.Builder
	for i := 0; i < len(s); i += 2 {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteString(s[i : i+2])
	}
	return b.String(), nil
}

func isObjectNotFound(err error) bool {
	var single *response.Error
	if errors.As(err, &single) {
		return single.ErrorCode == objectNotFoundErrorCode
	}

	var multiple *response.Errors
	if errors.As(err, &multiple) {
		for _, e := range multiple.Errors {
			if e.ErrorCode == objectNotFoundErrorCode {
				return true
			}
		}
	}
	return false
}
