package box

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"

	"github.com/Tomy2e/livebox-api-client"
	"github.com/Tomy2e/livebox-api-client/api/response"
)

// ErrNoONT is returned when the box has no built-in fiber modem (ONT), like the
// Livebox 4.
var ErrNoONT = errors.New("this box has no built-in fiber modem (ONT)")

// objectNotFound is sent by the box when the object does not exist on this model.
const objectNotFound response.ErrorCode = 196618

// addressError is returned when the user gives an invalid address.
type addressError struct{ address string }

func (e *addressError) Error() string {
	return fmt.Sprintf("%q is not a valid address: use something like %s or https://%s", e.address, DefaultAddress, DefaultAddress)
}

// redirectError explains why a redirection is refused. The details may contain
// the address of a device, the reason does not.
type redirectError struct{ reason, details string }

func (e *redirectError) Error() string { return e.reason + e.details }

// explainConnectionError tells the user what to do when the connection fails.
func explainConnectionError(err error, baseURL string) error {
	var (
		certificateErr *tls.CertificateVerificationError
		redirectErr    *redirectError
		dnsErr         *net.DNSError
		networkErr     *net.OpError
		urlErr         *url.Error
	)
	switch {
	case errors.Is(err, livebox.ErrInvalidCredentials):
		return fmt.Errorf("wrong password: use the one of the administration page of the box (%s)", baseURL)
	case errors.As(err, &certificateErr):
		return fmt.Errorf("the box uses an unknown certificate: if you are connected to your own box, try again with --insecure-tls (details: %w)", err)
	case errors.As(err, &redirectErr):
		return redirectErr
	case errors.As(err, &dnsErr), errors.As(err, &networkErr), errors.As(err, &urlErr) && urlErr.Timeout():
		return fmt.Errorf("no answer from %s: check that this computer is connected to the box, or give the address of the box with --ip (details: %w)", baseURL, err)
	default:
		return fmt.Errorf("unexpected answer from %s: check that it is a Livebox or a Funbox, or get help with GO-BOX --debug (details: %w)", baseURL, err)
	}
}

func isObjectNotFound(err error) bool {
	var single *response.Error
	if errors.As(err, &single) {
		return single.ErrorCode == objectNotFound
	}

	var multiple *response.Errors
	if errors.As(err, &multiple) {
		for _, e := range multiple.Errors {
			if e.ErrorCode == objectNotFound {
				return true
			}
		}
	}
	return false
}
