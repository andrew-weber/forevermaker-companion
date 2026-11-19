//go:build windows

package upload

import (
	"os"

	"golang.org/x/sys/windows"
)

// PrepareKeys lets a console deliver R without Enter. Ctrl+C still stops the program.
// A non-console reader is left unchanged.
func PrepareKeys(in *os.File) (func(), error) {
	handle := windows.Handle(in.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(handle, &mode); err != nil {
		return func() {}, nil
	}

	next := mode &^ (windows.ENABLE_LINE_INPUT | windows.ENABLE_ECHO_INPUT)
	next |= windows.ENABLE_PROCESSED_INPUT
	if err := windows.SetConsoleMode(handle, next); err != nil {
		return nil, err
	}

	return func() {
		_ = windows.SetConsoleMode(handle, mode)
	}, nil
}
