//go:build !windows

package ui

// enableANSI reports whether the terminal understands ANSI escape codes.
func enableANSI() bool { return true }
