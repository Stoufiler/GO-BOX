// Package api fetches the settings of a Livebox/Funbox and displays them.
package api

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/Tomy2e/livebox-api-client"
)

const requestTimeout = 30 * time.Second

// Options are the options of NewClient.
type Options struct {
	// Address is an IP address or a host name, optionally with a port and an
	// http:// or https:// scheme.
	Address string
	// Password is the admin password of the box.
	Password string
	// InsecureTLS disables the verification of the certificate of the box.
	InsecureTLS bool
	// Debug receives the responses of the box, without their private values. It
	// is optional.
	Debug io.Writer
}

// NewClient creates a new Livebox API client.
func NewClient(options Options) (*livebox.Client, error) {
	baseURL, err := parseAddress(options.Address)
	if err != nil {
		return nil, err
	}

	client, err := livebox.NewClient(
		options.Password,
		livebox.WithAddress(baseURL),
		livebox.WithHTTPClient(newHTTPClient(options.InsecureTLS, options.Debug)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}
	return client, nil
}

// CheckConnection checks that the box is reachable and accepts the password.
func CheckConnection(ctx context.Context, client *livebox.Client) error {
	_, err := GetMacAddress(ctx, client)

	var certErr *tls.CertificateVerificationError
	if errors.As(err, &certErr) {
		return fmt.Errorf("%w (if this is really your box, retry with --insecure-tls)", err)
	}
	return err
}

// newHTTPClient returns an HTTP client that only ever talks to the box: the
// requests contain the admin password, so they must not go through a proxy nor
// follow a redirection to another host.
func newHTTPClient(insecureTLS bool, debug io.Writer) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSClientConfig = &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: insecureTLS, // #nosec G402 -- opt-in, boxes use self-signed certificates
	}

	return &http.Client{
		Transport:     &boxTransport{base: transport, debug: debug},
		Timeout:       requestTimeout,
		CheckRedirect: checkRedirect,
	}
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	first := via[0]
	switch {
	case len(via) >= 5:
		return errors.New("too many redirections")
	case !strings.EqualFold(req.URL.Hostname(), first.URL.Hostname()):
		return fmt.Errorf("refusing to send the password to another host (%q)", req.URL.Host)
	case via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https":
		return errors.New("refusing to be redirected from HTTPS to HTTP")
	case req.Method != first.Method:
		// 301, 302 and 303 drop the body of the request.
		return fmt.Errorf("the box redirects to another address, retry with --ip %s://%s", req.URL.Scheme, req.URL.Host)
	}
	return nil
}

// parseAddress converts the address given by the user to a base URL.
func parseAddress(address string) (string, error) {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		if ip, err := netip.ParseAddr(address); err == nil && ip.Is6() {
			address = "[" + strings.ReplaceAll(address, "%", "%25") + "]"
		}
		address = "http://" + address
	}

	u, err := url.Parse(address)
	if err != nil {
		return "", fmt.Errorf("invalid box address: %w", err)
	}

	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil ||
		strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("invalid box address %q: expected something like 192.168.1.1 or https://192.168.1.1", address)
	}

	return u.Scheme + "://" + u.Host, nil
}
