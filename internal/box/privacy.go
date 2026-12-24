package box

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/Stoufiler/go-box/internal/safetext"
)

// This file prepares the texts that the users publish in an issue: they must not
// identify the user nor contain a secret.

const hidden = "<hidden>"

// publicKeys are the keys whose text is useful to fix a bug and does not
// identify the user. The text of any other key is hidden, so that a key that is
// unknown to GO-BOX cannot leak a secret.
var publicKeys = []string{
	// DeviceInfo.
	"Country", "HardwareVersion", "Manufacturer", "ModelName", "ProductClass", "SoftwareVersion",
	// WAN.
	"ConnectionState", "ConnectionStateIPv6", "GponState", "LastConnectionError", "LastConnectionErrorIPv6",
	"LinkState", "LinkType", "Protocol", "WanMode", "WanState",
	// ONT.
	"EquipmentId", "ONTSoftwareVersion0", "ONTSoftwareVersion1", "OnuState", "PonMode", "VendorId",
}

// errorKeys are the keys that contain an error message.
var errorKeys = []string{"description", "info"}

// publicOptions are the DHCP options that only describe the model of the box.
var publicOptions = []string{"60", "77"}

// describeBody returns a JSON body without its private values.
func describeBody(body []byte) string {
	// The boxes sometimes add "null" after the response.
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return fmt.Sprintf("(not JSON, %d bytes)", len(body))
	}

	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(hidePrivateValues(value)); err != nil {
		return fmt.Sprintf("(%d bytes)", len(body))
	}
	return strings.TrimSpace(safetext.Clean(out.String()))
}

func hidePrivateValues(value any) any {
	switch v := value.(type) {
	case map[string]any:
		public := make(map[string]any, len(v))
		for key, child := range v {
			public[hidePrivateText(key)] = hidePrivateValue(key, child)
		}
		return public
	case []any:
		public := make([]any, len(v))
		for i, child := range v {
			public[i] = hidePrivateValues(child)
		}
		return public
	case string:
		if v == "" {
			return v
		}
		return fmt.Sprintf("<hidden, %d characters>", len(v))
	default:
		return v // A number, a boolean or null.
	}
}

func hidePrivateValue(key string, value any) any {
	if slices.Contains(publicOptions, key) {
		return value
	}
	text, isText := value.(string)
	switch {
	case !isText || text == "":
		return hidePrivateValues(value)
	case slices.Contains(publicKeys, key):
		return text
	case slices.Contains(errorKeys, key):
		return hidePrivateText(text)
	case strings.Contains(strings.ToLower(key), "password"):
		return hidden // Its length is private too.
	default:
		return hidePrivateValues(value)
	}
}

// PublicError describes an error without the private values it may contain.
func PublicError(err error, options Options) string {
	var (
		addressErr     *addressError
		redirectErr    *redirectError
		certificateErr *tls.CertificateVerificationError
	)
	switch {
	case errors.As(err, &addressErr):
		return "the address is not valid"
	case errors.As(err, &redirectErr):
		return redirectErr.reason
	case errors.As(err, &certificateErr):
		// The text contains the name of the certificate, which contains the
		// serial number of the box.
		return fmt.Sprintf("the certificate is refused (%T)", certificateErr.Err)
	}

	text := err.Error()
	for _, private := range []string{options.Password, hostName(options.Address)} {
		if len(private) >= 4 {
			text = strings.ReplaceAll(text, private, hidden)
		}
	}
	return safetext.Clean(hidePrivateText(text))
}

// hostName returns the host of the address, unless it is an IP address: these
// are handled by hidePrivateText.
func hostName(address string) string {
	baseURL, err := parseAddress(address)
	if err != nil {
		return ""
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	if _, err := netip.ParseAddr(u.Hostname()); err == nil {
		return ""
	}
	return u.Hostname()
}

var (
	emailPattern = regexp.MustCompile(`[^\s"'<>@]+@[^\s"'<>@]+`)
	// bytesPattern matches a MAC address or the DHCP option 90.
	bytesPattern  = regexp.MustCompile(`(?i)\b[0-9a-f]{2}([:-][0-9a-f]{2}){5,}\b`)
	ipv4Pattern   = regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}\b`)
	ipv6Pattern   = regexp.MustCompile(`(?i)[0-9a-f]*:[0-9a-f:.]*[0-9a-f:]`)
	serialPattern = regexp.MustCompile(`\b[A-Za-z0-9]{10,}\b`)
	digitPattern  = regexp.MustCompile(`\d`)
)

// hidePrivateText hides what looks like a private value in a free text.
func hidePrivateText(text string) string {
	text = emailPattern.ReplaceAllString(text, hidden)
	text = bytesPattern.ReplaceAllString(text, hidden)
	text = ipv4Pattern.ReplaceAllStringFunc(text, hidePublicIP)
	text = ipv6Pattern.ReplaceAllStringFunc(text, hidePublicIP)
	return serialPattern.ReplaceAllStringFunc(text, func(word string) string {
		if len(digitPattern.FindAllString(word, 3)) == 3 {
			return hidden
		}
		return word
	})
}

// hidePublicIP hides an IP address, unless it only exists in a local network.
func hidePublicIP(text string) string {
	ip, err := netip.ParseAddr(text)
	if err != nil || ip.IsLoopback() || (ip.Is4() && ip.IsPrivate()) {
		return text
	}
	return hidden
}
