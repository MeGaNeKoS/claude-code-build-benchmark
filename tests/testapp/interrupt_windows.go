//go:build windows

package testapp

import (
	"os"
	"syscall"
)

const ctrlBreakEvent = 1

var generateConsoleCtrlEvent = syscall.NewLazyDLL("kernel32.dll").NewProc("GenerateConsoleCtrlEvent")

func childSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

func sendInterrupt(process *os.Process) error {
	delivered, _, err := generateConsoleCtrlEvent.Call(ctrlBreakEvent, uintptr(process.Pid))
	if delivered == 0 {
		return err
	}
	return nil
}
