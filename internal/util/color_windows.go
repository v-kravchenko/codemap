package util

import (
	"os"
	"syscall"
)

// enableVT: the console of stdout reads ANSI sequences (Windows 10 on); false for one that cannot,
// such as the old console, where they would print as text.
func enableVT() bool {
	const enableVirtualTerminalProcessing = 0x4
	h := syscall.Handle(os.Stdout.Fd())
	var mode uint32
	if syscall.GetConsoleMode(h, &mode) != nil {
		return true // no console: a pipe or a terminal emulator that reads them itself
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true
	}
	r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode").Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing))
	return r != 0
}
