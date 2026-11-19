package auth

import (
	"os/exec"
	"runtime"
)

// OpenBrowser opens the approval page in the system browser.
func OpenBrowser(page string) error {
	var command *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", page)
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", page)
	default:
		command = exec.Command("xdg-open", page)
	}

	return command.Start()
}
