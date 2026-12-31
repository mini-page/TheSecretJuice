//go:build windows

package helpui

import (
	"os"

	"golang.org/x/sys/windows"
)

func isTTY() bool {
	info, err := os.Stdout.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &mode) == nil
}
