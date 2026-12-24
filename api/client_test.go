package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// boxHandler simulates the API of a box. Responses are indexed by
// "service.method"; the password is "secret".
func boxHandler(responses map[string]string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, err := decodeRequest(r)
		if err != nil || r.URL.Path != "/ws" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if req.Method == "createContext" {
			if req.Parameters["password"] != "secret" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Add("Set-Cookie", "fc4718c6/sessid=session; path=/; SameSite=Strict; HttpOnly")
			_, _ = w.Write([]byte(`{"status":0,"data":{"contextID":"context","username":"admin","groups":"http,admin"}}`))
			return
		}

		if r.Header.Get("X-Context") != "context" || !strings.Contains(r.Header.Get("Cookie"), "sessid=session") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(responses[req.Service+"."+req.Method]))
	})
}

var wanStatus = map[string]string{
	"NMC.getWANStatus": `{"status":true,"data":{"MACAddress":"58:00:00:00:00:A0"}}`,
}

func checkConnection(t *testing.T, address, password string, insecureTLS bool) error {
	t.Helper()
	client, err := NewClient(Options{Address: address, Password: password, InsecureTLS: insecureTLS})
	if err != nil {
		t.Fatalf("NewClient(%q): %v", address, err)
	}
	return CheckConnection(t.Context(), client)
}

func wantErrorContaining(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got error %v, want one containing %q", err, want)
	}
}

func TestCheckConnection(t *testing.T) {
	box := httptest.NewServer(boxHandler(wanStatus))
	defer box.Close()

	if err := checkConnection(t, box.URL, "secret", false); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	wantErrorContaining(t, checkConnection(t, box.URL, "wrong", false), "invalid login or password")
}

func TestSelfSignedCertificate(t *testing.T) {
	box := httptest.NewTLSServer(boxHandler(wanStatus))
	defer box.Close()

	wantErrorContaining(t, checkConnection(t, box.URL, "secret", false), "--insecure-tls")
	if err := checkConnection(t, box.URL, "secret", true); err != nil {
		t.Errorf("unexpected error with insecure TLS: %v", err)
	}
}

func TestRedirectToHTTPSOnSameHost(t *testing.T) {
	box := httptest.NewTLSServer(boxHandler(wanStatus))
	defer box.Close()

	for status, wantErr := range map[int]string{
		http.StatusTemporaryRedirect: "",
		http.StatusFound:             "retry with --ip https://",
	} {
		redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, box.URL+"/ws", status)
		}))
		defer redirect.Close()

		err := checkConnection(t, redirect.URL, "secret", true)
		if wantErr != "" {
			wantErrorContaining(t, err, wantErr)
		} else if err != nil {
			t.Errorf("status %d: unexpected error: %v", status, err)
		}
	}
}

func TestPasswordIsNotSentToAnotherHost(t *testing.T) {
	var hits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer other.Close()
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)

	box := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, otherURL+"/ws", http.StatusTemporaryRedirect)
	}))
	defer box.Close()

	wantErrorContaining(t, checkConnection(t, box.URL, "secret", false), "another host")
	if hits.Load() != 0 {
		t.Error("the request was forwarded to another host")
	}
}

func TestHTTPClientIgnoresProxy(t *testing.T) {
	client := newHTTPClient(false, nil)
	if client.Transport.(*boxTransport).base.(*http.Transport).Proxy != nil {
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
