//go:build !windows

package ui

import (
	"os"
	"os/exec"
)

// disableEcho turns off terminal echo via stty and returns a restore func.
func disableEcho() func() {
	cmd := exec.Command("stty", "-echo")
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		return func() {}
	}
	return func() {
		restore := exec.Command("stty", "echo")
		restore.Stdin = os.Stdin
		restore.Run()
	}
}
