package upload

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteInboxUpdatesTheAddonOnce(t *testing.T) {
	root := t.TempDir()
	addon := filepath.Join(root, "_forever_", "Interface", "AddOns", "ForeverMaker")
	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(addon, "ForeverMaker.toc"), []byte("## Title: ForeverMaker\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	classic := filepath.Join(root, "_classic_era_", "Interface", "AddOns", "ForeverMaker")
	if err := os.MkdirAll(filepath.Dir(classic), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(addon, classic); err != nil {
		t.Fatal(err)
	}

	dirs, err := AddonDirs(root)
	if err != nil || len(dirs) != 1 {
		t.Fatalf("dirs %v err %v", dirs, err)
	}

	quest := InboxQuest{Game: "classic", Import: "!FM:1!\nid k3J8aQ_z\nrev 1\n", Name: "Daklulim", Realm: "Westfall"}
	if _, err := WriteInbox(dirs, []InboxQuest{quest, {Game: "retail", Import: "nope"}}); err != nil {
		t.Fatal(err)
	}

	body, err := os.ReadFile(filepath.Join(addon, "InboxData.lua"))
	if err != nil {
		t.Fatal(err)
	}

	text := string(body)
	if !strings.Contains(text, `game = "classic"`) || !strings.Contains(text, `name = "Daklulim"`) || !strings.Contains(text, `realm = "Westfall"`) || !strings.Contains(text, "k3J8aQ_z") || strings.Contains(text, "retail") {
		t.Fatalf("inbox %s", text)
	}

	info, err := os.Stat(filepath.Join(addon, "InboxData.lua"))
	if err != nil {
		t.Fatal(err)
	}

	if wrote, err := WriteInbox(dirs, []InboxQuest{quest}); err != nil || wrote {
		t.Fatal(err)
	}

	again, err := os.Stat(filepath.Join(addon, "InboxData.lua"))
	if err != nil || !again.ModTime().Equal(info.ModTime()) {
		t.Fatal("unchanged inbox was rewritten")
	}
}
