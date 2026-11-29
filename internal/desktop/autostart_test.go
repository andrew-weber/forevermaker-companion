package desktop

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestStartupEntryQuotesAPath(t *testing.T) {
	entry := linuxEntry(`/home/a web/ForeverMaker`)
	if !strings.Contains(entry, "Exec=\"/home/a web/ForeverMaker\"\n") {
		t.Fatal(entry)
	}

	if windowsCommand(`C:\Program Files\ForeverMaker.exe`) != `"C:\Program Files\ForeverMaker.exe"` {
		t.Fatal(windowsCommand(`C:\Program Files\ForeverMaker.exe`))
	}

	plist := darwinPlist(`/Applications/ForeverMaker & Co`)
	if !strings.Contains(plist, "<string>/Applications/ForeverMaker &amp; Co</string>") || !strings.Contains(plist, "<key>RunAtLoad</key>") {
		t.Fatal(plist)
	}
}

func TestSetStartupWritesAndRemovesTheLoginEntry(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip()
	}

	root := t.TempDir()
	exe := filepath.Join(root, "forevermaker-desktop")
	if err := SetStartup(true, exe, root); err != nil {
		t.Fatal(err)
	}

	on, err := StartupOn(root)
	if err != nil || !on {
		t.Fatalf("on %v err %v", on, err)
	}

	body, err := os.ReadFile(loginPath(root))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(body), exe) {
		t.Fatalf("entry %s", body)
	}

	if err := SetStartup(false, exe, root); err != nil {
		t.Fatal(err)
	}

	on, err = StartupOn(root)
	if err != nil || on {
		t.Fatalf("on %v err %v", on, err)
	}
}

func loginPath(root string) string {
	if runtime.GOOS == "darwin" {
		path, err := darwinPath(root)
		if err != nil {
			return ""
		}

		return path
	}

	path, err := linuxPath(root)
	if err != nil {
		return ""
	}

	return path
}
