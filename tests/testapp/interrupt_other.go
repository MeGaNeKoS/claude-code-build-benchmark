//go:build !windows

package testapp

import (
	"os"
	"syscall"
)

func childSysProcAttr() *syscall.SysProcAttr {
	return nil
}

func sendInterrupt(process *os.Process) error {
	return process.Signal(os.Interrupt)
}
