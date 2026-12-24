package box

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Stoufiler/go-box/internal/box/boxtest"
)

func TestHidePrivateText(t *testing.T) {
	for text, want := range map[string]string{
		// Private values.
		"user@orange.pl refused":                       hidden + " refused",
		"mac 58:00:00:00:00:A0!":                       "mac " + hidden + "!",
		"mac 58-00-00-00-00-a0":                        "mac " + hidden,
		"option 00:00:00:1a:09:00:00:05":               "option " + hidden,
		"serial SMBS031E9F7D":                          "serial " + hidden,
		"A1B2C3-Livebox Nautilus-XX00000YY000000":      "A1B2C3-Livebox Nautilus-" + hidden,
		"lookup on 90.1.2.3:53":                        "lookup on " + hidden + ":53",
		"dial tcp [2a01:cb00::1]:80: refused":          "dial tcp [" + hidden + "]:80: refused",
		"dial tcp [fe80::1234:5678:9abc:def0]: failed": "dial tcp [" + hidden + "]: failed",
		// Useful values.
		`Post "http://192.168.1.1/ws": dial tcp 192.168.1.1:80: connect: connection refused`: `Post "http://192.168.1.1/ws": dial tcp 192.168.1.1:80: connect: connection refused`,
		"Error: 196618, Description: Object or parameter not found, Info: NeMo.Intf.veip0":   "Error: 196618, Description: Object or parameter not found, Info: NeMo.Intf.veip0",
		"json: cannot unmarshal string into Go struct field .status of type int":             "json: cannot unmarshal string into Go struct field .status of type int",
		"net/http: request canceled (Client.Timeout exceeded while awaiting headers)":        "net/http: request canceled (Client.Timeout exceeded while awaiting headers)",
		"encoding/hex: invalid byte: U+007A 'z'":                                             "encoding/hex: invalid byte: U+007A 'z'",
	} {
		if got := hidePrivateText(text); got != want {
			t.Errorf("hidePrivateText(%q)\n got %q\nwant %q", text, got, want)
		}
	}
}

func TestPublicError(t *testing.T) {
	tlsServer := httptest.NewTLSServer(boxtest.Livebox())
	defer tlsServer.Close()
	redirect := httptest.NewServer(http.RedirectHandler("http://my-server.example/ws", http.StatusTemporaryRedirect))
	defer redirect.Close()

	for name, test := range map[string]struct {
		address  string
		want     string
		dontWant string
	}{
		"address":     {"http://admin:hunter2@192.168.1.1", "the address is not valid", "hunter2"},
		"host name":   {"my-box.invalid", hidden, "my-box"},
		"certificate": {tlsServer.URL, "the certificate is refused", "x509: "},
		"redirection": {redirect.URL, "the box redirects to another device", "my-server"},
	} {
		t.Run(name, func(t *testing.T) {
			options := Options{Address: test.address, Password: boxtest.Password}
			_, err := Connect(t.Context(), options)
			if err == nil {
				t.Fatal("expected an error")
			}
			got := PublicError(err, options)
			if !strings.Contains(got, test.want) || strings.Contains(got, test.dontWant) {
				t.Errorf("got %q, want %q without %q", got, test.want, test.dontWant)
			}
		})
	}
}

func TestPublicErrorHidesThePassword(t *testing.T) {
	got := PublicError(errors.New("failed with hunter2\n\x1b[2J"), Options{Password: "hunter2"})
	if want := "failed with <hidden> [2J"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
