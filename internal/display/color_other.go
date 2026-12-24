//go:build !windows

package display

import "os"

// enableColors tells if the terminal supports colors.
func enableColors(*os.File) bool { return true }
