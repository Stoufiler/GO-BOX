// Package box reads the settings of a Livebox or a Funbox. It never changes them.
package box

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/Tomy2e/livebox-api-client"
	"github.com/Tomy2e/livebox-api-client/api/request"
)

// DefaultAddress is the address of a box that uses its original settings.
const DefaultAddress = "192.168.1.1"

const requestTimeout = 30 * time.Second

// Options tell how to connect to a box.
type Options struct {
	// Address is an IP address or a host name, optionally with a port and an
	// http:// or https:// scheme.
	Address string
	// Password is the password of the administration page of the box.
	Password string
	// InsecureTLS accepts any HTTPS certificate.
	InsecureTLS bool
	// Record is called after each exchange with the box. It is optional.
	Record func(Exchange)
}

// Client is a connection to a box.
type Client struct {
	api *livebox.Client
}

// Connect logs in to a box.
func Connect(ctx context.Context, options Options) (*Client, error) {
	baseURL, err := parseAddress(options.Address)
	if err != nil {
		return nil, err
	}

	api, err := livebox.NewClient(
		options.Password,
		livebox.WithAddress(baseURL),
		livebox.WithHTTPClient(newHTTPClient(options.InsecureTLS, options.Record)),
	)
	if err != nil {
		return nil, fmt.Errorf("could not create the client: %w", err)
	}
	client := &Client{api: api}

	// The library only logs in when it sends the first request.
	if _, err := call[any](ctx, client, "NMC", "getWANStatus", nil); err != nil {
		return nil, explainConnectionError(err, baseURL)
	}
	return client, nil
}

// call calls a method of the box and decodes its response.
func call[T any](ctx context.Context, c *Client, service, method string, parameters request.Parameters) (T, error) {
	var response T
	err := c.api.Request(ctx, request.New(service, method, parameters), &response)
	return response, err
}

// newHTTPClient returns an HTTP client that only talks to the box: the requests
// contain the password, so they must not go through a proxy nor follow a
// redirection to another host.
func newHTTPClient(insecureTLS bool, record func(Exchange)) *http.Client {
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.Proxy = nil
	base.TLSClientConfig = &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: insecureTLS, // #nosec G402 -- opt-in, the boxes use self-signed certificates
	}

	return &http.Client{
		Transport:     &transport{base: base, record: record},
		Timeout:       requestTimeout,
		CheckRedirect: checkRedirect,
	}
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	first, last := via[0], via[len(via)-1]
	switch {
	case len(via) >= 5:
		return &redirectError{reason: "the box redirects too many times"}
	case !strings.EqualFold(req.URL.Hostname(), first.URL.Hostname()):
		return &redirectError{"the box redirects to another device", fmt.Sprintf(" (%s): the password was not sent to it", req.URL.Host)}
	case last.URL.Scheme == "https" && req.URL.Scheme != "https":
		return &redirectError{"the box redirects from HTTPS to HTTP", ", which is not secure"}
	case req.Method != first.Method:
		// 301, 302 and 303 drop the body of the request.
		return &redirectError{"the box uses another address", fmt.Sprintf(": try again with --ip %s://%s", req.URL.Scheme, req.URL.Host)}
	}
	return nil
}

// parseAddress converts the address given by the user to a base URL.
func parseAddress(address string) (string, error) {
	baseURL := strings.TrimSpace(address)
	if !strings.Contains(baseURL, "://") {
		if ip, err := netip.ParseAddr(baseURL); err == nil && ip.Is6() {
			baseURL = "[" + strings.ReplaceAll(baseURL, "%", "%25") + "]"
		}
		baseURL = "http://" + baseURL
	}

	u, err := url.Parse(baseURL)
	if err != nil ||
		(u.Scheme != "http" && u.Scheme != "https") ||
		u.Hostname() == "" || u.User != nil ||
		strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", &addressError{address}
	}
	return u.Scheme + "://" + u.Host, nil
}
