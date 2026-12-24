package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func debugOutput(t *testing.T, responses map[string]string, password string) string {
	t.Helper()
	box := httptest.NewServer(boxHandler(responses))
	defer box.Close()

	var debug strings.Builder
	client, err := NewClient(Options{Address: box.URL, Password: password, Debug: &debug})
	if err != nil {
		t.Fatal(err)
	}
	// Only the logs matter, some of these requests are expected to fail.
	_, _ = GetMacAddress(t.Context(), client)
	_, _ = GetPPPInfos(t.Context(), client)
	_, _ = GetOntInfos(t.Context(), client)
	_, _ = GetDHCPInfos(t.Context(), client)
	return debug.String()
}

func TestDebugHidesPrivateValues(t *testing.T) {
	got := debugOutput(t, map[string]string{
		"NMC.getWANStatus":        `{"status":true,"data":{"LinkType":"gpon","MACAddress":"58:PRIVATE","IPAddress":"PRIVATE","NewKey":["PRIVATE",{"a":"PRIVATE"}]}}null`,
		"NMC.get":                 `{"status":{"Username":"PRIVATE","Password":"PRIVATE","ProductClass":{"nested":"PRIVATE"}}}`,
		"NeMo.Intf.veip0.getMIBs": `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBSPRIVATE","VendorId":"SMBS\u001b[2J","OnuId":17,"RegistrationID":""}}}}`,
		"NeMo.Intf.data.getMIBs":  `{"status":{"dhcp":{"dhcp_data":{"SentOption":{"77":{"Value":"2b46"},"90":{"Value":"PRIVATE"}}}}}}`,
	}, "secret")

	for _, private := range []string{"PRIVATE", "secret", "session", `"context"`, "\x1b"} {
		if strings.Contains(got, private) {
			t.Errorf("%q must be hidden in:\n%s", private, got)
		}
	}
	for _, public := range []string{
		"sah.Device.Information.createContext", "NMC.getWANStatus", `"LinkType":"gpon"`, `"VendorId":"SMBS\u001b[2J"`,
		`"OnuId":17`, `"RegistrationID":""`, `"77":{"Value":"2b46"}`, `"SerialNumber":"<hidden, 11 characters>"`,
	} {
		if !strings.Contains(got, public) {
			t.Errorf("%q not found in:\n%s", public, got)
		}
	}
}

func TestDebugShowsFailures(t *testing.T) {
	if got := debugOutput(t, nil, "wrong"); !strings.Contains(got, "< 401 (not JSON, 0 bytes)") || strings.Contains(got, "wrong") {
		t.Errorf("unexpected logs:\n%s", got)
	}
	if got := debugOutput(t, map[string]string{"NMC.get": "<html>PRIVATE</html>"}, "secret"); !strings.Contains(got, "< 200 (not JSON, 20 bytes)") {
		t.Errorf("unexpected logs:\n%s", got)
	}
}

func TestResponseSizeIsLimited(t *testing.T) {
	box := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, maxResponseSize+1))
	}))
	defer box.Close()
	wantErrorContaining(t, checkConnection(t, box.URL, "secret", false), "larger than")
}
