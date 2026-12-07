//go:build windows

package ui

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	enableVirtualTerminalProcessing = 0x0004
	enableEchoInput                 = 0x0004
)

var (
	kernel32    = syscall.NewLazyDLL("kernel32.dll")
	procGetMode = kernel32.NewProc("GetConsoleMode")
	procSetMode = kernel32.NewProc("SetConsoleMode")
)

// enableANSI turns on ANSI escape processing for the Windows console. Without
// it, classic PowerShell/cmd windows print raw "←[36m" sequences instead of
// colours. Returns false when stdout is not a console that supports it.
func enableANSI() bool {
	h := syscall.Handle(os.Stdout.Fd())
	var mode uint32
	if r, _, _ := procGetMode.Call(uintptr(h), uintptr(unsafe.Pointer(&mode))); r == 0 {
		return true // redirected to a file/pipe: leave behaviour unchanged
	}
	r, _, _ := procSetMode.Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing))
	return r != 0
}

// disableEcho turns off input echo (for pasting a token) and returns a
// function that restores the previous console mode.
func disableEcho() func() {
	h := syscall.Handle(os.Stdin.Fd())
	var mode uint32
	if r, _, _ := procGetMode.Call(uintptr(h), uintptr(unsafe.Pointer(&mode))); r == 0 {
		return func() {}
	}
	procSetMode.Call(uintptr(h), uintptr(mode&^enableEchoInput))
	return func() { procSetMode.Call(uintptr(h), uintptr(mode)) }
}
