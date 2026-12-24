package safetext

import (
	"os/exec"
	"testing"
)

func TestClean(t *testing.T) {
	for text, want := range map[string]string{
		"SMBS031E9F7D":        "SMBS031E9F7D",
		"Hasło do Neostrady":  "Hasło do Neostrady",
		"first\nsecond":       "first second",
		"\x1b[2J\x1b]0;a\x07": "[2J]0;a",
		"a\u202eb\u200bc":     "abc",
		"\x1b":                "",
	} {
		if got := Clean(text); got != want {
			t.Errorf("Clean(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestShellQuote(t *testing.T) {
	for text, want := range map[string]string{
		"SMBS031E9F7D": "SMBS031E9F7D",
		"v1 beta":      "'v1 beta'",
		"a; reboot":    "'a; reboot'",
		"a\nreboot":    "'a reboot'",
		"a'b":          `'a'\''b'`,
	} {
		if got := ShellQuote(text); got != want {
			t.Errorf("ShellQuote(%q) = %q, want %q", text, got, want)
		}
	}
}

// Check the quoting with a real shell.
func TestShellQuoteWithShell(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no shell on this system")
	}
	for _, text := range []string{"abc", "a b", "a'b", "''", `a"b\c`, "$(echo x)", "`echo x`", "a;b|c&d>e<f", "$HOME", "*", "~", "#a", "!a", "é"} {
		out, err := exec.CommandContext(t.Context(), sh, "-c", "printf %s "+ShellQuote(text)).Output() // #nosec G204 -- this is the purpose of the test
		if err != nil || string(out) != text {
			t.Errorf("the shell reads %q as %q (error: %v)", text, out, err)
		}
	}
}
