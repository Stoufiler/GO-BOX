package box

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/Tomy2e/livebox-api-client/api/request"
)

// DHCPOptions are the options that a Livebox sends to get an IP address.
type DHCPOptions struct {
	// VendorClass is the option 60, for example "sagem".
	VendorClass string
	// UserClass is the option 77, for example
	// "FSVDSL_livebox.Internet.softathome.Livebox5".
	UserClass string
	// Authentication is the option 90, as bytes separated by colons. It
	// identifies the customer.
	Authentication string
}

// DHCPv6Options are the options that Orange France expects to give an IPv6
// prefix, written as UniFi expects them.
type DHCPv6Options struct {
	// ClientID is the option 1.
	ClientID string
	// Authentication is the option 11, as bytes without separator.
	Authentication string
	// UserClass is the option 15.
	UserClass string
	// VendorClass is the option 16, as bytes without separator.
	VendorClass string
}

// enterpriseNumbers contains the number of the manufacturers of the Liveboxes, by
// vendor class: https://www.iana.org/assignments/enterprise-numbers
var enterpriseNumbers = map[string]uint32{
	"sagem":    1038,
	"arcadyan": 32981,
}

// DHCPv6 converts the settings of the IPv4 connection: the options have the same
// content, but another format. An option stays empty if the box did not give the
// value it comes from, or if the manufacturer is unknown.
func (w LiveboxWAN) DHCPv6() DHCPv6Options {
	options := DHCPv6Options{
		Authentication: strings.ReplaceAll(w.DHCP.Authentication, ":", ""),
		UserClass:      w.DHCP.UserClass,
	}
	if w.MACAddress != "" {
		// Type of identifier (3, a link-layer address), then type of hardware
		// (1, Ethernet): RFC 8415, section 11.4.
		options.ClientID = "00:03:00:01:" + w.MACAddress
	}
	if class := w.DHCP.VendorClass; enterpriseNumbers[class] != 0 {
		// Enterprise number, then length of the text: RFC 8415, section 21.16.
		options.VendorClass = fmt.Sprintf("%08X%04X%X", enterpriseNumbers[class], len(class), class)
	}
	return options
}

func (c *Client) dhcpOptions(ctx context.Context) (DHCPOptions, error) {
	type option struct {
		Value string `json:"Value"`
	}
	type mibs struct {
		DHCP struct {
			Data struct {
				SentOption struct {
					Option60 option `json:"60"`
					Option77 option `json:"77"`
					Option90 option `json:"90"`
				} `json:"SentOption"`
			} `json:"dhcp_data"`
		} `json:"dhcp"`
	}
	response, err := call[statusResponse[mibs]](ctx, c, "NeMo.Intf.data", "getMIBs", request.Parameters{"mibs": "dhcp"})
	if err != nil {
		return DHCPOptions{}, fmt.Errorf("could not read the DHCP options: %w", err)
	}
	sent := response.Status.DHCP.Data.SentOption

	vendorClass, err := hex.DecodeString(sent.Option60.Value)
	if err != nil {
		return DHCPOptions{}, fmt.Errorf("could not decode the DHCP option 60: %w", err)
	}
	userClass, err := hex.DecodeString(sent.Option77.Value)
	if err != nil {
		return DHCPOptions{}, fmt.Errorf("could not decode the DHCP option 77: %w", err)
	}
	authentication, err := separateBytes(sent.Option90.Value)
	if err != nil {
		return DHCPOptions{}, fmt.Errorf("could not decode the DHCP option 90: %w", err)
	}

	return DHCPOptions{
		VendorClass:    string(vendorClass),
		UserClass:      decodeUserClass(userClass),
		Authentication: authentication,
	}, nil
}

// decodeUserClass removes the first byte of the option 77, which is the length
// of the text (RFC 3004). That byte often looks like a character: "+" is 43, the
// length for a Livebox 5, and "2" is 50, the length for a Livebox S.
func decodeUserClass(option []byte) string {
	if len(option) > 1 {
		if length := int(option[0]); length > 0 && length < len(option) {
			return string(option[1 : 1+length])
		}
	}
	return string(option)
}

// separateBytes adds a colon between the bytes of a hexadecimal text.
func separateBytes(s string) (string, error) {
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
