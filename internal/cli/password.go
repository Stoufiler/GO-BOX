package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Stoufiler/go-box/internal/display"
	"golang.org/x/term"
)

// askPassword asks for the password of the box without displaying it.
func askPassword(out io.Writer, address string) (string, error) {
	fd := int(os.Stdin.Fd()) // #nosec G115 -- a file descriptor always fits in an int
	if !term.IsTerminal(fd) {
		return "", errors.New("the password is missing: run GO-BOX in a terminal, or set the " + passwordVariable + " environment variable")
	}

	display.PasswordQuestion(out, address)
	password, err := term.ReadPassword(fd)
	fmt.Fprintln(out)
	if err != nil {
		return "", fmt.Errorf("could not read the password: %w", err)
	}
	return string(password), nil
}
