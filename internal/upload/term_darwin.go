//go:build darwin

package upload

import "golang.org/x/sys/unix"

func termiosRequests() (uint, uint) {
	return unix.TIOCGETA, unix.TIOCSETA
}
