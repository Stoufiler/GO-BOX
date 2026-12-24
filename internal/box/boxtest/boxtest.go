// Package boxtest simulates a box, for the tests.
package boxtest

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"strings"
)

// Password is the password of the simulated box.
const Password = "secret"

// NoONT is the response of a box that has no built-in fiber modem.
const NoONT = `{"status":null,"errors":[{"error":196618,"description":"Object or parameter not found","info":"NeMo.Intf.veip0"}]}`

// Responses contains the responses of a box, indexed by "service.method".
type Responses map[string]string

// Livebox returns the responses of a complete box. It also has the PPPoE
// credentials of a Funbox.
func Livebox() Responses {
	return Responses{
		"DeviceInfo.get":                   `{"status":{"ProductClass":"Livebox 5","SoftwareVersion":"1.2.3"}}`,
		"NMC.getWANStatus":                 `{"status":true,"data":{"MACAddress":"58:00:00:00:00:A0"}}`,
		"NMC.get":                          `{"status":{"Username":"user@orange.pl","Password":"s3cr3t"}}`,
		"NeMo.Intf.veip0.getMIBs":          `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBS031E9F7D","VendorId":"SMBS","HardwareVersion":"HW","ONTSoftwareVersion0":"V0","ONTSoftwareVersion1":"V1"}}}}`,
		"NeMo.Intf.data.getFirstParameter": `{"status":832}`,
		"NeMo.Intf.data.getMIBs":           `{"status":{"dhcp":{"dhcp_data":{"SentOption":{"60":{"Value":"736167656d"},"77":{"Value":"03616263"},"90":{"Value":"001a0D"}}}}}}`,
	}
}

// With returns a copy of the responses where one of them is replaced.
func (r Responses) With(method, response string) Responses {
	r = maps.Clone(r)
	r[method] = response
	return r
}

// ServeHTTP implements http.Handler.
func (r Responses) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	var call struct {
		Service, Method string
		Parameters      map[string]any
	}
	if err := json.NewDecoder(req.Body).Decode(&call); err != nil || req.URL.Path != "/ws" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if call.Method == "createContext" {
		if call.Parameters["password"] != Password {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Add("Set-Cookie", "fc4718c6/sessid=session; path=/; SameSite=Strict; HttpOnly")
		_, _ = io.WriteString(w, `{"status":0,"data":{"contextID":"context","username":"admin","groups":"http,admin"}}`)
		return
	}

	if req.Header.Get("X-Context") != "context" || !strings.Contains(req.Header.Get("Cookie"), "sessid=session") {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	_, _ = io.WriteString(w, r[call.Service+"."+call.Method])
}
