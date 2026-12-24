//go:build !windows

package main

import (
	"os"
	"syscall"
)

const terminate = syscall.SIGTERM

func enableANSI(*os.File) (func(), bool) { return func() {}, true }
