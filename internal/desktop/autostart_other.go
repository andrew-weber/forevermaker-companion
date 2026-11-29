//go:build !windows

package desktop

import "fmt"

func setWindows(bool, string) error {
	return fmt.Errorf("starting at sign-in is not available on this system")
}

func windowsOn() (bool, error) {
	return false, fmt.Errorf("starting at sign-in is not available on this system")
}
