package desktop

import "testing"

func TestVersionCaption(t *testing.T) {
	previous := Version
	t.Cleanup(func() { Version = previous })

	Version = "v0.1.3"
	if VersionCaption() != "Version v0.1.3" {
		t.Fatalf("caption: %q", VersionCaption())
	}

	Version = "dev"
	if VersionCaption() != "Version dev" {
		t.Fatalf("dev caption: %q", VersionCaption())
	}
}
