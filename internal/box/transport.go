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

// Exchange is a request sent to the box and its answer, without the private
// values.
type Exchange struct {
	Request string
	Answer  string
}

// transport limits the size of the responses and, if record is set, records the
// exchanges with the box.
type transport struct {
	base   http.RoundTripper
	record func(Exchange)
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	res, body, err := t.send(req)
	if t.record != nil {
		exchange := Exchange{Request: describeRequest(req), Answer: "no answer"}
		if err == nil {
			exchange.Answer = fmt.Sprintf("%d %s", res.StatusCode, describeBody(body))
		}
		t.record(exchange)
	}
	if err != nil {
		return nil, err
	}
	res.Body = io.NopCloser(bytes.NewReader(body))
	return res, nil
}

func (t *transport) send(req *http.Request) (*http.Response, []byte, error) {
	res, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseSize+1))
	if err != nil {
		return nil, nil, err
	}
	if len(body) > maxResponseSize {
		return nil, nil, fmt.Errorf("the response is larger than %d bytes", maxResponseSize)
	}
	return res, body, nil
}

// describeRequest returns the name of the called method. It does not contain the
// parameters, because the password is one of them during the login.
func describeRequest(req *http.Request) string {
	var call struct{ Service, Method string }
	if req.GetBody != nil {
		if body, err := req.GetBody(); err == nil {
			defer func() { _ = body.Close() }()
			_ = json.NewDecoder(body).Decode(&call) // An empty name is enough if it fails.
		}
	}
	return safetext.Clean(fmt.Sprintf("%s %s.%s", req.URL.Scheme, call.Service, call.Method))
}
