package main

import (
	"os"
	"os/exec"
	"syscall"
)

const ctrlBreakEvent = 1

var generateConsoleCtrlEvent = syscall.NewLazyDLL("kernel32.dll").NewProc("GenerateConsoleCtrlEvent")

func prepareInterrupt(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

func sendInterrupt(process *os.Process) error {
	delivered, _, callErr := generateConsoleCtrlEvent.Call(ctrlBreakEvent, uintptr(process.Pid))
	if delivered == 0 {
		return callErr
	}
	return nil
}
