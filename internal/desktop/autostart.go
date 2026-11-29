package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	linuxName  = "forevermaker.desktop"
	darwinName = "xyz.forevermaker.companion.plist"
	runName    = "ForeverMaker"
)

// SetStartup remembers whether ForeverMaker should open at sign-in.
// An empty root uses this computer's real login entry. Tests pass a temporary directory.
func SetStartup(on bool, exe, root string) error {
	if strings.ContainsAny(exe, "\n\r") {
		return fmt.Errorf("the program path could not be saved")
	}

	switch runtime.GOOS {
	case "linux":
		path, err := linuxPath(root)
		if err != nil {
			return err
		}

		return setFile(on, path, linuxEntry(exe))
	case "darwin":
		path, err := darwinPath(root)
		if err != nil {
			return err
		}

		return setFile(on, path, darwinPlist(exe))
	case "windows":
		return setWindows(on, exe)
	default:
		return fmt.Errorf("starting at sign-in is not available on this system")
	}
}

// StartupOn reports whether a login entry is saved.
// An empty root uses this computer's real login entry.
func StartupOn(root string) (bool, error) {
	switch runtime.GOOS {
	case "linux":
		path, err := linuxPath(root)
		if err != nil {
			return false, err
		}

		return fileOn(path)
	case "darwin":
		path, err := darwinPath(root)
		if err != nil {
			return false, err
		}

		return fileOn(path)
	case "windows":
		return windowsOn()
	default:
		return false, nil
	}
}

func setFile(on bool, path, body string) error {
	if !on {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, []byte(body), 0o644)
}

func fileOn(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func linuxPath(root string) (string, error) {
	if root == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}

		root = dir
	}

	return filepath.Join(root, "autostart", linuxName), nil
}

func darwinPath(root string) (string, error) {
	if root == "" {
		dir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		root = dir
	}

	return filepath.Join(root, "Library", "LaunchAgents", darwinName), nil
}

func linuxEntry(exe string) string {
	return "[Desktop Entry]\nType=Application\nVersion=1.0\nName=ForeverMaker\nComment=Keep ForeverMaker signed in and watching the game\nExec=" + desktopExec(exe) + "\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"
}

func desktopExec(exe string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`).Replace(exe)
	if strings.ContainsAny(escaped, " \t") {
		return `"` + escaped + `"`
	}

	return escaped
}

func darwinPlist(exe string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>xyz.forevermaker.companion</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + xmlEscape(exe) + `</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
</dict>
</plist>
`
}

func xmlEscape(text string) string {
	return strings.NewReplacer(`&`, `&amp;`, `<`, `&lt;`, `>`, `&gt;`).Replace(text)
}

func windowsCommand(exe string) string {
	return `"` + strings.ReplaceAll(exe, `"`, "") + `"`
}
