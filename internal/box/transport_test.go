package box

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Stoufiler/go-box/internal/box/boxtest"
)

// record returns the text of all the exchanges with a simulated box.
func record(t *testing.T, responses boxtest.Responses, password string) string {
	t.Helper()
	server := httptest.NewServer(responses)
	defer server.Close()

	var text strings.Builder
	client, err := Connect(t.Context(), Options{Address: server.URL, Password: password, Record: func(e Exchange) {
		text.WriteString("> " + e.Request + "\n< " + e.Answer + "\n")
	}})
	if err == nil {
		// Only the exchanges matter, some of these requests are expected to fail.
		_, _ = client.ONT(t.Context())
		_, _ = client.LiveboxWAN(t.Context())
		_, _ = client.FunboxWAN(t.Context())
	}
	return text.String()
}

func TestRecordHidesPrivateValues(t *testing.T) {
	got := record(t, boxtest.Responses{
		"NMC.getWANStatus":                 `{"status":true,"data":{"LinkType":"gpon","MACAddress":"58:PRIVATE","IPAddress":"PRIVATE","NewKey":["PRIVATE",{"a":"PRIVATE"}],"58:00:00:00:00:A0":1}}null`,
		"NMC.get":                          `{"status":{"Username":"PRIVATE","Password":"PRIVATE","ProductClass":{"nested":"PRIVATE"}}}`,
		"NeMo.Intf.data.getFirstParameter": `{"errors":[{"error":1,"description":"failed for user@orange.pl","info":"SMBS031E9F7D"}]}`,
		"NeMo.Intf.veip0.getMIBs":          `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBSPRIVATE","VendorId":"SMBS\u001b[2J","OnuId":17,"RegistrationID":""}}}}`,
	}, boxtest.Password)

	for _, private := range []string{"PRIVATE", boxtest.Password, "session", `"context"`, "\x1b", "58:00", "user@", "031E9F7D", "127.0.0.1"} {
		if strings.Contains(got, private) {
			t.Errorf("%q must be hidden in:\n%s", private, got)
		}
	}
	for _, public := range []string{
		"> http sah.Device.Information.createContext\n< 200 {", "NMC.getWANStatus", `"LinkType":"gpon"`, `"VendorId":"SMBS\u001b[2J"`,
		`"OnuId":17`, `"RegistrationID":""`, `"SerialNumber":"<hidden, 11 characters>"`, `"description":"failed for <hidden>"`,
	} {
		if !strings.Contains(got, public) {
			t.Errorf("%q not found in:\n%s", public, got)
		}
	}
}

func TestRecordShowsFailures(t *testing.T) {
	if got := record(t, nil, "wrong"); !strings.Contains(got, "< 401 (not JSON, 0 bytes)") || strings.Contains(got, "wrong") {
		t.Errorf("unexpected exchanges:\n%s", got)
	}
	html := boxtest.Livebox().With("NeMo.Intf.veip0.getMIBs", "<html>PRIVATE</html>")
	if got := record(t, html, boxtest.Password); !strings.Contains(got, "< 200 (not JSON, 20 bytes)") {
		t.Errorf("unexpected exchanges:\n%s", got)
	}
}

func TestResponseSizeIsLimited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, maxResponseSize+1))
	}))
	defer server.Close()
	wantErrorContaining(t, tryConnect(t, server.URL, boxtest.Password, false), "larger than")
}
