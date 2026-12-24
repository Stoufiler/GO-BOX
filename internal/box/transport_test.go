package box

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Stoufiler/go-box/internal/box/boxtest"
)

func debugOutput(t *testing.T, responses boxtest.Responses, password string) string {
	t.Helper()
	server := httptest.NewServer(responses)
	defer server.Close()

	var debug strings.Builder
	client, err := Connect(t.Context(), Options{Address: server.URL, Password: password, Debug: &debug})
	if err == nil {
		// Only the logs matter, some of these requests are expected to fail.
		_, _ = client.ONT(t.Context())
		_, _ = client.LiveboxWAN(t.Context())
		_, _ = client.FunboxWAN(t.Context())
	}
	return debug.String()
}

func TestDebugHidesPrivateValues(t *testing.T) {
	got := debugOutput(t, boxtest.Responses{
		"NMC.getWANStatus":                 `{"status":true,"data":{"LinkType":"gpon","MACAddress":"58:PRIVATE","IPAddress":"PRIVATE","NewKey":["PRIVATE",{"a":"PRIVATE"}]}}null`,
		"NMC.get":                          `{"status":{"Username":"PRIVATE","Password":"PRIVATE","ProductClass":{"nested":"PRIVATE"}}}`,
		"NeMo.Intf.data.getFirstParameter": `{"status":832}`,
		"NeMo.Intf.veip0.getMIBs":          `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBSPRIVATE","VendorId":"SMBS\u001b[2J","OnuId":17,"RegistrationID":""}}}}`,
		"NeMo.Intf.data.getMIBs":           `{"status":{"dhcp":{"dhcp_data":{"SentOption":{"77":{"Value":"2b46"},"90":{"Value":"PRIVATE"}}}}}}`,
	}, boxtest.Password)

	for _, private := range []string{"PRIVATE", boxtest.Password, "session", `"context"`, "\x1b"} {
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
	html := boxtest.Livebox().With("NeMo.Intf.veip0.getMIBs", "<html>PRIVATE</html>")
	if got := debugOutput(t, html, boxtest.Password); !strings.Contains(got, "< 200 (not JSON, 20 bytes)") {
		t.Errorf("unexpected logs:\n%s", got)
	}
}

func TestResponseSizeIsLimited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, maxResponseSize+1))
	}))
	defer server.Close()
	wantErrorContaining(t, tryConnect(t, server.URL, boxtest.Password, false), "larger than")
}
