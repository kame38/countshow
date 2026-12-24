package main

import (
	"golang.org/x/sys/windows"
	"os"
	"syscall"
)

const terminate = syscall.SIGTERM

func enableANSI(f *os.File) (func(), bool) {
	h := windows.Handle(f.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil || windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) != nil {
		return nil, false
	}
	return func() { windows.SetConsoleMode(h, mode) }, true
}
