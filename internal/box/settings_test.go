package box

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/Stoufiler/go-box/internal/box/boxtest"
)

func connectTo(t *testing.T, responses boxtest.Responses) *Client {
	t.Helper()
	server := httptest.NewServer(responses)
	t.Cleanup(server.Close)

	client, err := Connect(t.Context(), Options{Address: server.URL, Password: boxtest.Password})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestDevice(t *testing.T) {
	got, err := connectTo(t, boxtest.Livebox()).Device(t.Context())
	if want := (Device{Model: "Livebox 5", Firmware: "1.2.3"}); err != nil || got != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestLiveboxWAN(t *testing.T) {
	got, err := connectTo(t, boxtest.Livebox()).LiveboxWAN(t.Context())
	want := LiveboxWAN{
		VLANID:     832,
		MACAddress: "58:00:00:00:00:A0",
		DHCP:       DHCPOptions{VendorClass: "sagem", UserClass: "abc", Authentication: "00:1a:0D"},
	}
	if err != nil || got != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestFunboxWAN(t *testing.T) {
	got, err := connectTo(t, boxtest.Livebox()).FunboxWAN(t.Context())
	want := FunboxWAN{VLANID: 832, PPPoE: PPPoE{Username: "user@orange.pl", Password: "s3cr3t"}}
	if err != nil || got != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestONT(t *testing.T) {
	for name, test := range map[string]struct {
		response string
		want     ONT
		wantErr  error
	}{
		"complete": {
			response: `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBS031E9F7D","VendorId":"ABCD","HardwareVersion":"HW","ONTSoftwareVersion0":"V0","ONTSoftwareVersion1":"V1"}}}}`,
			want:     ONT{SerialNumber: "SMBS031E9F7D", VendorID: "ABCD", HardwareVersion: "HW", SoftwareVersion0: "V0", SoftwareVersion1: "V1"},
		},
		"vendor from serial number": {
			response: `{"status":{"gpon":{"veip0":{"SerialNumber":"SMBS031E9F7D"}}}}`,
			want:     ONT{SerialNumber: "SMBS031E9F7D", VendorID: "SMBS"},
		},
		"empty":  {response: `{"status":{}}`},
		"no ONT": {response: boxtest.NoONT, wantErr: ErrNoONT},
	} {
		t.Run(name, func(t *testing.T) {
			client := connectTo(t, boxtest.Livebox().With("NeMo.Intf.veip0.getMIBs", test.response))
			got, err := client.ONT(t.Context())
			if !errors.Is(err, test.wantErr) || got != test.want {
				t.Errorf("got %+v, %v; want %+v, %v", got, err, test.want, test.wantErr)
			}
		})
	}
}

func TestInvalidDHCPOptions(t *testing.T) {
	const format = `{"status":{"dhcp":{"dhcp_data":{"SentOption":{"60":{"Value":"%s"},"77":{"Value":"%s"},"90":{"Value":"%s"}}}}}}`
	for option, response := range map[string]string{
		"option 60": fmt.Sprintf(format, "zz", "00", "00"),
		"option 77": fmt.Sprintf(format, "00", "zz", "00"),
		"option 90": fmt.Sprintf(format, "00", "00", "000"),
	} {
		_, err := connectTo(t, boxtest.Livebox().With("NeMo.Intf.data.getMIBs", response)).LiveboxWAN(t.Context())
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

// The expected values are the ones of the guides to replace a Livebox:
// https://github.com/fgero/dhcpv6-mod/blob/main/docs/UNIFI_OS_4_4.md
// https://docs.opnsense.org/manual/how-tos/orange_fr_fttp.html
func TestDHCPv6(t *testing.T) {
	wan := LiveboxWAN{MACAddress: "58:00:00:00:00:A0", DHCP: DHCPOptions{
		VendorClass:    "sagem",
		UserClass:      "FSVDSL_livebox.Internet.softathome.Livebox6",
		Authentication: "00:00:1a:09",
	}}
	want := DHCPv6Options{
		ClientID:       "00:03:00:01:58:00:00:00:00:A0",
		Authentication: "00001a09",
		UserClass:      "FSVDSL_livebox.Internet.softathome.Livebox6",
		VendorClass:    "0000040E0005736167656D",
	}
	if got := wan.DHCPv6(); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	// The value for a Livebox S: https://lafibre.info/remplacer-livebox/guide-de-connexion-fibre-directement-sur-un-routeur-voire-meme-en-2gbps/5160/
	for class, want := range map[string]string{"arcadyan": "000080D50008617263616479616E", "unknown": ""} {
		wan.DHCP.VendorClass = class
		if got := wan.DHCPv6().VendorClass; got != want {
			t.Errorf("vendor class %q: got %q, want %q", class, got, want)
		}
	}

	// A prefix without its value would look like a valid setting.
	if got := (LiveboxWAN{}).DHCPv6(); got != (DHCPv6Options{}) {
		t.Errorf("got %+v without any setting from the box", got)
	}
}
