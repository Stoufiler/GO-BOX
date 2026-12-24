package display

import (
	"io"
	"os"

	"golang.org/x/term"
)

// The styles are standard ones, so that they follow the theme of the terminal.
const (
	styleTitle   = "\x1b[1;36m" // Bold cyan.
	styleStrong  = "\x1b[1m"    // Bold: what the user has to find or to answer.
	styleCopy    = "\x1b[32m"   // Green: what the user has to copy.
	styleWarning = "\x1b[33m"   // Yellow.
	styleError   = "\x1b[31m"   // Red.
	styleLink    = "\x1b[4m"    // Underlined.
	styleReset   = "\x1b[0m"
)

// colorWriter marks a writer that displays colors.
type colorWriter struct{ io.Writer }

// WithColors returns a writer that displays colors if out is a terminal that
// supports them. Otherwise, it returns out: a file must not contain colors.
func WithColors(out io.Writer) io.Writer {
	file, ok := out.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" { // https://no-color.org
		return out
	}
	if !term.IsTerminal(int(file.Fd())) || !enableColors(file) { // #nosec G115 -- a file descriptor always fits in an int
		return out
	}
	return colorWriter{out}
}

func hasColors(out io.Writer) bool {
	_, ok := out.(colorWriter)
	return ok
}

// paint adds a style to a text if out displays colors. The text must be clean: it
// must not contain the control characters of a value sent by the box.
func paint(out io.Writer, style, text string) string {
	if !hasColors(out) {
		return text
	}
	return style + text + styleReset
}
