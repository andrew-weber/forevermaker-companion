"""Point the Windows build at OpenGL ES through EGL, and show a dialog if that fails."""

import json
import pathlib
import sys

cache = pathlib.Path(sys.argv[1])
out = pathlib.Path(sys.argv[2])
version = sys.argv[3]
root = cache / f"fyne.io/fyne/v2@{version}"
out.mkdir(parents=True, exist_ok=True)

replacements = {
    root / "internal/driver/glfw/glfw_es.go": (
        """func initWindowHints() {
	glfw.WindowHint(glfw.ClientAPI, glfw.OpenGLESAPI)
	glfw.WindowHint(glfw.ContextVersionMajor, 2)
	glfw.WindowHint(glfw.ContextVersionMinor, 0)
}""",
        """func initWindowHints() {
	glfw.WindowHint(glfw.ClientAPI, glfw.OpenGLESAPI)
	glfw.WindowHint(glfw.ContextCreationAPI, glfw.EGLContextAPI)
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
}""",
    ),
    root / "internal/painter/gl/gl_es.go": (
        """import (
	"strings"

	gl "github.com/go-gl/gl/v3.1/gles2"

	"fyne.io/fyne/v2"
)""",
        """import (
	"strings"
	"unsafe"

	gl "github.com/go-gl/gl/v3.1/gles2"
	"github.com/go-gl/glfw/v3.3/glfw"

	"fyne.io/fyne/v2"
)""",
    ),
}

init_old = "\terr := gl.Init()\n"
init_new = """\terr := gl.InitWithProcAddrFunc(func(name string) unsafe.Pointer {
\t\treturn glfw.GetProcAddress(name)
\t})
"""

failed_old = """func (d *gLDriver) initFailed(msg string, err error) {
	fyne.LogError(msg, err)

	if !running.Load() {
		d.Quit()
	} else {
		os.Exit(1)
	}
}"""
failed_new = """func (d *gLDriver) initFailed(msg string, err error) {
	fyne.LogError(msg, err)
	logError(msg, err)

	if !running.Load() {
		d.Quit()
	} else {
		os.Exit(1)
	}
}"""

overlay = {}
for src, (old, new) in replacements.items():
    text = src.read_text()
    if old not in text:
        sys.exit(f"pattern missing in {src}")
    text = text.replace(old, new, 1)
    if src.name == "gl_es.go":
        if init_old not in text:
            sys.exit(f"Init() missing in {src}")
        text = text.replace(init_old, init_new, 1)
    dest = out / src.name
    dest.write_text(text)
    overlay[str(src)] = str(dest)

driver = root / "internal/driver/glfw/driver.go"
text = driver.read_text()
if failed_old not in text:
    sys.exit(f"initFailed missing in {driver}")
dest = out / "driver.go"
dest.write_text(text.replace(failed_old, failed_new, 1))
overlay[str(driver)] = str(dest)

(out / "overlay.json").write_text(json.dumps({"Replace": overlay}, indent=2) + "\n")
print(out / "overlay.json")
