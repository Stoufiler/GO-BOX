package display

import (
	"os"

	"golang.org/x/sys/windows"
)

// enableColors tells if the terminal supports colors. The console of Windows only
// does after this request, and its old versions never do.
func enableColors(terminal *os.File) bool {
	console := windows.Handle(terminal.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(console, &mode); err != nil {
		return false
	}
	return windows.SetConsoleMode(console, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}
