package upload

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomeDotfileMovesBesideTheSession(t *testing.T) {
	home := t.TempDir()
	configDir := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("FOREVERMAKER_CONFIG", "")
	old := filepath.Join(home, ".forevermaker.config")
	body := []byte("wow=/games/wow\nurl=http://localhost:3000\n")
	if err := os.WriteFile(old, body, 0o600); err != nil {
		t.Fatal(err)
	}

	folder, err := LoadGame()
	if err != nil || folder != "/games/wow" {
		t.Fatalf("folder %q err %v", folder, err)
	}

	site, err := LoadSite()
	if err != nil || site != "http://localhost:3000" {
		t.Fatalf("site %q err %v", site, err)
	}

	moved := filepath.Join(configDir, "forevermaker", "config")
	got, err := os.ReadFile(moved)
	if err != nil || string(got) != string(body) {
		t.Fatalf("moved %q err %v", got, err)
	}

	info, err := os.Stat(moved)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v err %v", info.Mode().Perm(), err)
	}

	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("home dotfile remained")
	}
}
