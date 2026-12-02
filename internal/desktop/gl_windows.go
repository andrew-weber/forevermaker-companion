//go:build windows

package desktop

import (
	"embed"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// The Windows build writes these files before compiling. They are ANGLE plus
// a small library that asks ANGLE for Windows' software Direct3D renderer.
//
//go:embed winangle/libEGL.dll winangle/libEGL_angle.dll winangle/libGLESv2.dll winangle/d3dcompiler_47.dll winangle/stamp.txt winangle/NOTICE
var angleFiles embed.FS

// prepareWindowGraphics unpacks the bundled Direct3D libraries and puts them
// on the DLL search path. The window can then open on a machine with no
// graphics driver.
func prepareWindowGraphics() error {
	if err := installAngle(); err != nil {
		tell(err)
		return err
	}
	return nil
}

func installAngle() error {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "forevermaker", "angle")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	stamp, err := angleFiles.ReadFile("winangle/stamp.txt")
	if err != nil {
		return err
	}
	if !angleReady(dir, stamp) {
		entries, err := angleFiles.ReadDir("winangle")
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.Name() == "stamp.txt" {
				continue
			}
			body, err := angleFiles.ReadFile("winangle/" + entry.Name())
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, entry.Name()), body, 0o644); err != nil {
				return err
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "stamp.txt"), stamp, 0o644); err != nil {
			return err
		}
	}

	return windows.SetDllDirectory(dir)
}

func angleReady(dir string, stamp []byte) bool {
	current, err := os.ReadFile(filepath.Join(dir, "stamp.txt"))
	if err != nil || string(current) != string(stamp) {
		return false
	}
	for _, name := range []string{"libEGL.dll", "libEGL_angle.dll", "libGLESv2.dll", "d3dcompiler_47.dll"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || info.Size() == 0 {
			return false
		}
	}
	return true
}

func tell(err error) {
	text, convErr := windows.UTF16PtrFromString(strings.TrimSpace(err.Error()))
	if convErr != nil {
		return
	}
	caption, convErr := windows.UTF16PtrFromString("ForeverMaker")
	if convErr != nil {
		return
	}
	_, _ = windows.MessageBox(0, text, caption, windows.MB_OK|windows.MB_ICONERROR)
}
