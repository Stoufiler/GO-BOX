package commands

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Stoufiler/go-box/api"
)

const (
	gponResponse = `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBS031E9F7D","VendorId":"SMBS","HardwareVersion":"HW","ONTSoftwareVersion0":"V0","ONTSoftwareVersion1":"V1"}}}}`
	noOnt        = `{"status":null,"errors":[{"error":196618,"description":"Object or parameter not found","info":"NeMo.Intf.veip0"}]}`
)

// runAction executes an action against a simulated box and returns its output.
func runAction(t *testing.T, action boxAction, gpon string) string {
	t.Helper()
	responses := map[string]string{
		"sah.Device.Information.createContext": `{"status":0,"data":{"contextID":"context"}}`,
		"NMC.getWANStatus":                     `{"status":true,"data":{"MACAddress":"58:00:00:00:00:A0"}}`,
		"NMC.get":                              `{"status":{"Username":"user@orange.pl","Password":"s3cr3t"}}`,
		"NeMo.Intf.veip0.getMIBs":              gpon,
		"NeMo.Intf.data.getFirstParameter":     `{"status":832}`,
		"NeMo.Intf.data.getMIBs":               `{"status":{"dhcp":{"dhcp_data":{"SentOption":{"60":{"Value":"736167656d"},"77":{"Value":"03616263"},"90":{"Value":"001a"}}}}}}`,
	}
	box := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Service, Method string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Add("Set-Cookie", "fc4718c6/sessid=session; path=/")
		_, _ = w.Write([]byte(responses[req.Service+"."+req.Method]))
	}))
	defer box.Close()

	client, err := api.NewClient(api.Options{Address: box.URL, Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := action(t.Context(), client, strings.NewReader("HWTC\n"), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestActions(t *testing.T) {
	udm := []string{"VLAN ID           : 832", "MAC Address Clone : 58:00:00:00:00:A0", "OPTION 60    : sagem", "OPTION 77    : abc", "OPTION 90    : 00:1a"}
	ppp := []string{"PPPoE Username : user@orange.pl", "PPPoE Password : s3cr3t", "VLAN ID        : 832"}
	flash := []string{"flash set GPON_SN SMBS031E9F7D", "flash set PON_VENDOR_ID SMBS", "flash set OMCC_VER 136"}

	for name, test := range map[string]struct {
		action boxAction
		gpon   string
		want   []string
		flash  bool
	}{
		"livebox":                 {liveboxAction, gponResponse, udm, true},
		"livebox without ONT":     {liveboxAction, noOnt, udm, false},
		"funbox":                  {funboxAction, gponResponse, ppp, true},
		"funbox without ONT":      {funboxAction, noOnt, ppp, false},
		"funbox with empty infos": {funboxAction, `{"status":{}}`, ppp, false},
	} {
		t.Run(name, func(t *testing.T) {
			got := runAction(t, test.action, test.gpon)
			want := test.want
			if test.flash {
				want = append(append([]string{}, want...), flash...)
			} else if strings.Contains(got, "flash set GPON_SN") {
				t.Errorf("unexpected GPON commands in:\n%s", got)
			}
			for _, s := range want {
				if !strings.Contains(got, s) {
					t.Errorf("%q not found in:\n%s", s, got)
				}
			}
		})
	}
}
