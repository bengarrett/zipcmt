//go:build windows

package app

import (
	"os"

	"golang.org/x/sys/windows"
)

func termWidth() int {
	var info windows.ConsoleScreenBufferInfo
	err := windows.GetConsoleScreenBufferInfo(windows.Handle(os.Stdout.Fd()), &info)
	if err != nil {
		return 0
	}

	return int(info.Window.Right - info.Window.Left + 1)
}
