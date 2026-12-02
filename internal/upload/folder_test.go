package upload

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveGameAcceptsTheInstallAndRejectsAGameFolder(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	install := t.TempDir()
	era := filepath.Join(install, "_classic_era_")
	if err := os.Mkdir(era, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(filepath.Join(install, "_forever_"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := SaveGame(install); err != nil {
		t.Fatal(err)
	}

	saved, err := LoadGame()
	abs, absErr := filepath.Abs(install)
	if err != nil || absErr != nil || saved != abs {
		t.Fatalf("saved %q err %v %v", saved, err, absErr)
	}

	if err := SaveGame(era); err == nil || err.Error() != "that is one game folder; choose the folder that contains _classic_era_ or _forever_" {
		t.Fatalf("era err %v", err)
	}

	saved, err = LoadGame()
	if err != nil || saved != abs {
		t.Fatalf("saved after reject %q err %v", saved, err)
	}

	if err := SaveGame(t.TempDir()); err == nil || err.Error() != "choose the World of Warcraft folder that contains _classic_era_ or _forever_" {
		t.Fatalf("other err %v", err)
	}
}

func TestWatchChoiceStaysWithTheGameFolder(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	game := t.TempDir()
	if err := os.Mkdir(filepath.Join(game, "_forever_"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := SaveGame(game); err != nil {
		t.Fatal(err)
	}

	if err := SaveWatch(true); err != nil {
		t.Fatal(err)
	}

	on, err := LoadWatch()
	abs, absErr := filepath.Abs(game)
	if absErr != nil {
		t.Fatal(absErr)
	}

	folder, folderErr := LoadGame()
	if err != nil || folderErr != nil || !on || folder != abs {
		t.Fatalf("on %v folder %q err %v %v", on, folder, err, folderErr)
	}

	if err := SaveWatch(false); err != nil {
		t.Fatal(err)
	}

	on, err = LoadWatch()
	folder, folderErr = LoadGame()
	if err != nil || folderErr != nil || on || folder != abs {
		t.Fatalf("on %v folder %q err %v %v", on, folder, err, folderErr)
	}
}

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

func TestSyncedTimeStaysWithTheOtherSettings(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	at := time.Date(2026, 12, 1, 9, 4, 0, 0, time.Local)
	if err := SaveSynced(at); err != nil {
		t.Fatal(err)
	}

	if err := SaveWatch(true); err != nil {
		t.Fatal(err)
	}

	got, err := LoadSynced()
	if err != nil || !got.Equal(at) {
		t.Fatalf("synced %v err %v", got, err)
	}

	on, err := LoadWatch()
	if err != nil || !on {
		t.Fatalf("watch %v err %v", on, err)
	}
}
