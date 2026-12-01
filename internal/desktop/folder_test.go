package desktop

import "testing"

func TestFolderPath(t *testing.T) {
	path, err := folderPath("file:///home/aweb/Games/World%20of%20Warcraft")
	if err != nil || path != "/home/aweb/Games/World of Warcraft" {
		t.Fatalf("path %q err %v", path, err)
	}

	path, err = folderPath("/home/aweb/Games")
	if err != nil || path != "/home/aweb/Games" {
		t.Fatalf("plain %q err %v", path, err)
	}

	path, err = folderPath("  ")
	if err != nil || path != "" {
		t.Fatalf("empty %q err %v", path, err)
	}

	if _, err = folderPath("https://forevermaker.xyz/games"); err == nil {
		t.Fatal("remote folder")
	}
}
