//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func prepareInterrupt(*exec.Cmd) {}

func sendInterrupt(process *os.Process) error {
	return process.Signal(os.Interrupt)
}
