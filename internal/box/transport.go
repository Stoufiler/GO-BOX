package box

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Stoufiler/go-box/internal/safetext"
)

// maxResponseSize is far above the size of any response of a box.
const maxResponseSize = 10 << 20

// transport limits the size of the responses and, if debug is set, logs them.
type transport struct {
	base  http.RoundTripper
	debug io.Writer
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.debug != nil {
		fmt.Fprintf(t.debug, "[debug] > %s %s %s\n", req.Method, safetext.Clean(req.URL.String()), requestName(req))
	}

	res, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxResponseSize {
		return nil, fmt.Errorf("the response is larger than %d bytes", maxResponseSize)
	}
	res.Body = io.NopCloser(bytes.NewReader(body))

	if t.debug != nil {
		fmt.Fprintf(t.debug, "[debug] < %d %s\n", res.StatusCode, describeBody(body))
	}
	return res, nil
}

// requestName returns the name of the called method, without its parameters
// because they contain the password during the login.
func requestName(req *http.Request) string {
	if req.GetBody == nil {
		return ""
	}
	body, err := req.GetBody()
	if err != nil {
		return ""
	}
	defer func() { _ = body.Close() }()

	var call struct{ Service, Method string }
	if err := json.NewDecoder(body).Decode(&call); err != nil {
		return ""
	}
	return call.Service + "." + call.Method
}
