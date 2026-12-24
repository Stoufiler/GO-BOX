package box

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Stoufiler/go-box/internal/box/boxtest"
)

func tryConnect(t *testing.T, address, password string, insecureTLS bool) error {
	t.Helper()
	_, err := Connect(t.Context(), Options{Address: address, Password: password, InsecureTLS: insecureTLS})
	return err
}

func wantErrorContaining(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got error %v, want one containing %q", err, want)
	}
}

func TestConnect(t *testing.T) {
	server := httptest.NewServer(boxtest.Livebox())
	defer server.Close()

	if err := tryConnect(t, server.URL, boxtest.Password, false); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	wantErrorContaining(t, tryConnect(t, server.URL, "wrong", false), "wrong password")
}

func TestConnectErrorsAreExplained(t *testing.T) {
	stopped := httptest.NewServer(nil)
	stopped.Close()
	wantErrorContaining(t, tryConnect(t, stopped.URL, boxtest.Password, false), "check that this computer is connected to the box")

	notABox := httptest.NewServer(http.NotFoundHandler())
	defer notABox.Close()
	wantErrorContaining(t, tryConnect(t, notABox.URL, boxtest.Password, false), "check that it is a Livebox or a Funbox")
}

func TestConnectWithSelfSignedCertificate(t *testing.T) {
	server := httptest.NewTLSServer(boxtest.Livebox())
	defer server.Close()

	wantErrorContaining(t, tryConnect(t, server.URL, boxtest.Password, false), "--insecure-tls")
	if err := tryConnect(t, server.URL, boxtest.Password, true); err != nil {
		t.Errorf("unexpected error with InsecureTLS: %v", err)
	}
}

func TestConnectFollowsRedirectToHTTPS(t *testing.T) {
	server := httptest.NewTLSServer(boxtest.Livebox())
	defer server.Close()

	for status, wantErr := range map[int]string{
		http.StatusTemporaryRedirect: "",
		http.StatusFound:             "try again with --ip https://",
	} {
		redirect := httptest.NewServer(http.RedirectHandler(server.URL+"/ws", status))
		defer redirect.Close()

		err := tryConnect(t, redirect.URL, boxtest.Password, true)
		if wantErr != "" {
			wantErrorContaining(t, err, wantErr)
		} else if err != nil {
			t.Errorf("status %d: unexpected error: %v", status, err)
		}
	}
}

func TestPasswordIsNotSentToAnotherDevice(t *testing.T) {
	var hits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer other.Close()
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)

	server := httptest.NewServer(http.RedirectHandler(otherURL+"/ws", http.StatusTemporaryRedirect))
	defer server.Close()

	wantErrorContaining(t, tryConnect(t, server.URL, boxtest.Password, false), "another device")
	if hits.Load() != 0 {
		t.Error("the request was sent to another device")
	}
}

func TestRedirectToHTTPIsRefused(t *testing.T) {
	plain := httptest.NewServer(boxtest.Livebox())
	defer plain.Close()
	server := httptest.NewTLSServer(http.RedirectHandler(plain.URL+"/ws", http.StatusTemporaryRedirect))
	defer server.Close()

	wantErrorContaining(t, tryConnect(t, server.URL, boxtest.Password, true), "from HTTPS to HTTP")
}

func TestHTTPClientIgnoresProxy(t *testing.T) {
	client := newHTTPClient(false, nil)
	if client.Transport.(*transport).base.(*http.Transport).Proxy != nil {
		t.Error("the requests to the box must not go through a proxy")
	}
	if client.Timeout == 0 {
		t.Error("the HTTP client must have a timeout")
	}
}

func TestParseAddress(t *testing.T) {
	for address, want := range map[string]string{
		"192.168.1.1":              "http://192.168.1.1",
		" 192.168.1.1 ":            "http://192.168.1.1",
		"192.168.1.1:8080":         "http://192.168.1.1:8080",
		"livebox.home":             "http://livebox.home",
		"http://192.168.1.1/":      "http://192.168.1.1",
		"https://192.168.1.1":      "https://192.168.1.1",
		"fd00::1":                  "http://[fd00::1]",
		"[fd00::1]:8080":           "http://[fd00::1]:8080",
		"":                         "",
		"http://":                  "",
		"ftp://192.168.1.1":        "",
		"192.168.1.1/path":         "",
		"192.168.1.1@example.com":  "",
		"192.168.1.1?a=b":          "",
		"192.168.1.1#example.com":  "",
		"file:///etc/passwd":       "",
		"192.168.1.1 example.com":  "",
		"http://a:b@192.168.1.1":   "",
		"192.168.1.1\nexample.com": "",
	} {
		got, err := parseAddress(address)
		if got != want || (err != nil) != (want == "") {
			t.Errorf("parseAddress(%q) = %q, %v; want %q", address, got, err, want)
		}
	}
}
