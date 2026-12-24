package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
)

// maxResponseSize is far above the size of any response of a box.
const maxResponseSize = 10 << 20

// boxTransport limits the size of the responses and, if debug is set, logs them.
type boxTransport struct {
	base  http.RoundTripper
	debug io.Writer
}

func (t *boxTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.debug != nil {
		fmt.Fprintf(t.debug, "[debug] > %s %s %s\n", req.Method, printable(req.URL.String()), requestName(req))
	}

	res, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxResponseSize {
		return nil, fmt.Errorf("the response is larger than %d bytes", maxResponseSize)
	}
	res.Body = io.NopCloser(bytes.NewReader(body))

	if t.debug != nil {
		fmt.Fprintf(t.debug, "[debug] < %d %s\n", res.StatusCode, describeBody(body))
	}
	return res, nil
}

// requestName returns the name of the called method, without its parameters
// because they contain the password during the login.
func requestName(req *http.Request) string {
	if req.GetBody == nil {
		return ""
	}
	body, err := req.GetBody()
	if err != nil {
		return ""
	}
	defer func() { _ = body.Close() }()

	var call struct{ Service, Method string }
	if err := json.NewDecoder(body).Decode(&call); err != nil {
		return ""
	}
	return call.Service + "." + call.Method
}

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
	if err := encoder.Encode(redact(value)); err != nil {
		return fmt.Sprintf("(%d bytes)", len(body))
	}
	return printable(out.String())
}

// publicKeys are the keys whose text is useful to fix a bug and does not
// identify the user. The text of any other key is hidden, so that a key that is
// unknown to GO-BOX cannot leak a secret.
var publicKeys = []string{
	// Errors.
	"description", "info",
	// DeviceInfo.
	"Country", "HardwareVersion", "Manufacturer", "ModelName", "ProductClass", "SoftwareVersion",
	// WAN.
	"ConnectionState", "GponState", "LastConnectionError", "LinkState", "LinkType", "Protocol", "WanMode", "WanState",
	// ONT.
	"EquipmentId", "ONTSoftwareVersion0", "ONTSoftwareVersion1", "OnuState", "PonMode", "VendorId",
}

// publicOptions are the DHCP options that only describe the model of the box.
var publicOptions = []string{"60", "77"}

func redact(value any) any {
	switch v := value.(type) {
	case map[string]any:
		redacted := make(map[string]any, len(v))
		for key, child := range v {
			_, isText := child.(string)
			switch {
			case isText && slices.Contains(publicKeys, key):
				redacted[key] = child
			case slices.Contains(publicOptions, key):
				redacted[key] = child
			default:
				redacted[key] = redact(child)
			}
		}
		return redacted
	case []any:
		redacted := make([]any, len(v))
		for i, child := range v {
			redacted[i] = redact(child)
		}
		return redacted
	case string:
		if v == "" {
			return v
		}
		return fmt.Sprintf("<hidden, %d characters>", len(v))
	default:
		return v
	}
}
