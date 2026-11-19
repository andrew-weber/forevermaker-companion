//go:build unix

package upload

import (
	"os"

	"golang.org/x/sys/unix"
)

// PrepareKeys lets a terminal deliver R without Enter. Ctrl+C still stops the program.
// A non-terminal reader is left unchanged.
func PrepareKeys(in *os.File) (func(), error) {
	fd := int(in.Fd())
	get, set := termiosRequests()
	old, err := unix.IoctlGetTermios(fd, get)
	if err != nil {
		return func() {}, nil
	}

	next := *old
	next.Lflag &^= unix.ICANON | unix.ECHO
	next.Cc[unix.VMIN] = 1
	next.Cc[unix.VTIME] = 0
	if err := unix.IoctlSetTermios(fd, set, &next); err != nil {
		return nil, err
	}

	return func() {
		_ = unix.IoctlSetTermios(fd, set, old)
	}, nil
}
