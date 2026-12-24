package api

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tomy2e/livebox-api-client"
	"github.com/Tomy2e/livebox-api-client/api/request"
)

func decodeRequest(r *http.Request) (*request.Request, error) {
	var req request.Request
	err := json.NewDecoder(r.Body).Decode(&req)
	return &req, err
}

func newTestClient(t *testing.T, responses map[string]string) *livebox.Client {
	t.Helper()
	box := httptest.NewServer(boxHandler(responses))
	t.Cleanup(box.Close)

	client, err := NewClient(Options{Address: box.URL, Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestGetPPPInfos(t *testing.T) {
	client := newTestClient(t, map[string]string{
		"NMC.get": `{"status":{"WanMode":"GPON_PPP","Username":"user@orange.pl","Password":"s3cr3t"}}`,
	})

	got, err := GetPPPInfos(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	if want := (PPPInfo{Username: "user@orange.pl", Password: "s3cr3t"}); *got != want {
		t.Errorf("got %+v, want %+v", *got, want)
	}
}

func TestGetOntInfos(t *testing.T) {
	for name, test := range map[string]struct {
		response string
		want     OntInfo
		wantErr  error
	}{
		"complete": {
			response: `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBS031E9F7D","VendorId":"ABCD","HardwareVersion":"HW","ONTSoftwareVersion0":"V0","ONTSoftwareVersion1":"V1"}}}}`,
			want:     OntInfo{SerialNumber: "SMBS031E9F7D", VendorID: "ABCD", HardwareVersion: "HW", ONTSoftwareVersion0: "V0", ONTSoftwareVersion1: "V1"},
		},
		"vendor from serial number": {
			response: `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBS031E9F7D"}}}}`,
			want:     OntInfo{SerialNumber: "SMBS031E9F7D", VendorID: "SMBS"},
		},
		"empty": {
			response: `{"status":{}}`,
		},
		"no ONT": {
			response: `{"status":null,"errors":[{"error":196618,"description":"Object or parameter not found","info":"NeMo.Intf.veip0"}]}`,
			wantErr:  ErrNoOnt,
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := newTestClient(t, map[string]string{"NeMo.Intf.veip0.getMIBs": test.response})
			got, err := GetOntInfos(t.Context(), client)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("got error %v, want %v", err, test.wantErr)
			}
			if err == nil && *got != test.want {
				t.Errorf("got %+v, want %+v", *got, test.want)
			}
		})
	}
}

func TestGetDHCPInfos(t *testing.T) {
	const format = `{"status":{"dhcp":{"dhcp_data":{"SentOption":{"60":{"Value":"%s"},"77":{"Value":"%s"},"90":{"Value":"%s"}}}}}}`
	sagem := hex.EncodeToString([]byte("sagem"))
	livebox5 := hex.EncodeToString([]byte("+FSVDSL_livebox.Internet.softathome.Livebox5"))

	client := newTestClient(t, map[string]string{"NeMo.Intf.data.getMIBs": fmt.Sprintf(format, sagem, livebox5, "00001a0D")})
	got, err := GetDHCPInfos(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	want := DHCPInfo{Option60: "sagem", Option77: "FSVDSL_livebox.Internet.softathome.Livebox5", Option90: "00:00:1a:0D"}
	if *got != want {
		t.Errorf("got %+v, want %+v", *got, want)
	}

	for option, response := range map[string]string{
		"option 60": fmt.Sprintf(format, "zz", livebox5, "00"),
		"option 77": fmt.Sprintf(format, sagem, "zz", "00"),
		"option 90": fmt.Sprintf(format, sagem, livebox5, "000"),
	} {
		client := newTestClient(t, map[string]string{"NeMo.Intf.data.getMIBs": response})
		_, err := GetDHCPInfos(t.Context(), client)
		wantErrorContaining(t, err, option)
	}
}

func TestDecodeUserClass(t *testing.T) {
	for option, want := range map[string]string{
		"+FSVDSL_livebox.Internet.softathome.Livebox5":        "FSVDSL_livebox.Internet.softathome.Livebox5",
		"2FSVDSL_livebox.Internet.softathome.LiveboxNautilus": "FSVDSL_livebox.Internet.softathome.LiveboxNautilus",
		"FSVDSL_livebox.Internet.softathome.Livebox5":         "FSVDSL_livebox.Internet.softathome.Livebox5",
		"\x03a+b": "a+b",
		"\x00ab":  "\x00ab",
		"a":       "a",
		"":        "",
	} {
		if got := decodeUserClass([]byte(option)); got != want {
			t.Errorf("decodeUserClass(%q) = %q, want %q", option, got, want)
		}
	}
}
