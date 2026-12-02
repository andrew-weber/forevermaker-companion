package desktop

// Version is the release tag baked in by the desktop build.
// A build from source stays "dev".
var Version = "dev"

// VersionCaption is the line at the bottom of the window.
func VersionCaption() string {
	if Version == "" || Version == "dev" {
		return "Version dev"
	}

	return "Version " + Version
}
