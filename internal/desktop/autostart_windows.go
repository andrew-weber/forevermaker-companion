//go:build windows

package desktop

import (
	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func setWindows(on bool, exe string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}

	defer key.Close()

	if !on {
		err := key.DeleteValue(runName)
		if err == registry.ErrNotExist {
			return nil
		}

		return err
	}

	return key.SetStringValue(runName, windowsCommand(exe))
}

func windowsOn() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false, err
	}

	defer key.Close()

	_, _, err = key.GetStringValue(runName)
	if err == registry.ErrNotExist {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}
