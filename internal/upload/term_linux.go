//go:build linux

package upload

import "golang.org/x/sys/unix"

func termiosRequests() (uint, uint) {
	return unix.TCGETS, unix.TCSETS
}
