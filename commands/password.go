package commands

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

// promptPassword asks the user for a password without echoing it.
func promptPassword() (string, error) {
	fd := int(os.Stdin.Fd()) // #nosec G115 -- a file descriptor always fits in an int
	if !term.IsTerminal(fd) {
		return "", errors.New("no password given and the standard input is not a terminal: set the " + passwordEnvVar + " environment variable")
	}

	fmt.Fprint(os.Stderr, "Enter Password: ")
	password, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("could not read password: %w", err)
	}
	return string(password), nil
}
