package upload

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCharacterFilesFindsPerCharacterSaves(t *testing.T) {
	root := t.TempDir()
	character := filepath.Join(root, "Account", "PLAYER", "Westfall", "Daklulim", "SavedVariables")
	inbox := filepath.Join(root, "Account", "PLAYER", "SavedVariables")
	if err := os.MkdirAll(character, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(inbox, 0o755); err != nil {
		t.Fatal(err)
	}

	body := "ForeverMakerDB = {}\n"
	if err := os.WriteFile(filepath.Join(character, "ForeverMaker.lua"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(inbox, "ForeverMakerInbox.lua"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(inbox, "ForeverMaker.lua"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	saves, err := CharacterFiles(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(saves) != 1 || saves[0].Realm != "Westfall" || saves[0].Character != "Daklulim" || saves[0].Text != body {
		t.Fatalf("saves %#v", saves)
	}
}

func TestCharacterFilesSearchesEachVersion(t *testing.T) {
	root := t.TempDir()
	character := filepath.Join(root, "_forever_", "WTF", "Account", "PLAYER", "Westfall", "Daklulim", "SavedVariables")
	if err := os.MkdirAll(character, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(root, "Data"), 0o755); err != nil {
		t.Fatal(err)
	}

	body := "ForeverMakerDB = {}\n"
	if err := os.WriteFile(filepath.Join(character, "ForeverMaker.lua"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "Data", "ForeverMaker.lua"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	saves, err := CharacterFiles(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(saves) != 1 || saves[0].Character != "Daklulim" {
		t.Fatalf("saves %#v", saves)
	}
}

func TestOneFileRejectsTheInbox(t *testing.T) {
	root := t.TempDir()
	inbox := filepath.Join(root, "Account", "PLAYER", "SavedVariables")
	if err := os.MkdirAll(inbox, 0o755); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(inbox, "ForeverMaker.lua")
	if err := os.WriteFile(path, []byte("ForeverMakerDB = {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := OneFile(path); err == nil {
		t.Fatal("accepted an account file")
	}
}
