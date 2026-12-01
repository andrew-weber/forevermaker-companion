package desktop

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"forevermaker.local/companion/internal/addon"
	"forevermaker.local/companion/internal/upload"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestWindowSignsInAndOut(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	site, approve := site(t)
	defer site.Close()

	application := test.NewApp()
	defer application.Quit()

	view := newView(application, site.URL, t.TempDir(), "")
	view.window.Show()

	waitFor(t, func() bool {
		return view.status.String() == "You are not signed in." && !view.signIn.Disabled() && view.syncNow.Disabled() && view.syncLive.Disabled() && richText(view.syncHelp) == "Sign in to enable manual sync."
	})

	view.open = approve
	test.Tap(view.signIn)
	waitFor(t, func() bool {
		return view.status.String() == "You are signed in as Drew." && accountLinkIs(view.status, "Drew", site.URL+"/profile#account") && !view.signOut.Disabled() && view.signIn.Disabled() && view.syncNow.Disabled() && !view.syncLive.Disabled() && richText(view.syncHelp) == "Choose a game folder to enable manual sync."
	})

	test.Tap(view.signOut)
	waitFor(t, func() bool {
		return view.status.String() == "You are not signed in." && !accountLinkIs(view.status, "Drew", site.URL+"/profile#account") && view.signOut.Disabled() && !view.signIn.Disabled() && view.syncNow.Disabled() && view.syncLive.Disabled()
	})
}

func TestWindowWatchesTheGameFolder(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	var mu sync.Mutex
	gets := 0
	site, approve := countingSite(t, &mu, &gets)
	defer site.Close()

	game := t.TempDir()
	file := filepath.Join(game, "_classic_era_", "WTF", "Account", "PLAYER", "Westfall", "Daklulim", "SavedVariables", "ForeverMaker.lua")
	addon := filepath.Join(game, "_classic_era_", "Interface", "AddOns", "ForeverMaker")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(file, []byte("ForeverMakerDB = {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(addon, "ForeverMaker.toc"), []byte("## Title: ForeverMaker\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	application := test.NewApp()
	defer application.Quit()
	view := newView(application, site.URL, t.TempDir(), "")
	view.window.Show()
	view.open = approve
	view.pick = func() (string, error) { return game, nil }

	waitFor(t, func() bool {
		return !view.signIn.Disabled()
	})
	test.Tap(view.signIn)
	waitFor(t, func() bool {
		return view.status.String() == "You are signed in as Drew."
	})

	test.Tap(view.choose)
	abs, err := filepath.Abs(game)
	if err != nil {
		t.Fatal(err)
	}

	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return view.folderLabel.Text == abs && gets == 0 && !view.syncNow.Disabled() && view.syncLive.Text == "Sync Live"
	})

	test.Tap(view.syncNow)
	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return gets >= 1 && !view.syncNow.Disabled()
	})

	test.Tap(view.syncLive)
	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return gets >= 2 &&
			view.syncLive.Text == "Stop Live Sync" &&
			view.signIn.Disabled() &&
			view.signOut.Disabled() &&
			view.choose.Disabled() &&
			view.syncNow.Disabled() &&
			view.startup.Disabled()
	})

	on, err := upload.LoadWatch()
	if err != nil || !on {
		t.Fatalf("live saved %v err %v", on, err)
	}

	test.Tap(view.syncLive)
	waitFor(t, func() bool {
		return view.syncLive.Text == "Sync Live" &&
			view.notice.Text == "Live sync is off." &&
			!view.signOut.Disabled() &&
			!view.choose.Disabled() &&
			!view.syncNow.Disabled() &&
			!view.startup.Disabled()
	})

	on, err = upload.LoadWatch()
	if err != nil || on {
		t.Fatalf("live saved %v err %v", on, err)
	}
}

func TestWindowRejectsAGameFolder(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	application := test.NewApp()
	defer application.Quit()

	view := newView(application, "http://127.0.0.1:9", t.TempDir(), "")
	view.window.Show()
	era := filepath.Join(t.TempDir(), "_classic_era_")
	if err := os.Mkdir(era, 0o755); err != nil {
		t.Fatal(err)
	}

	view.pick = func() (string, error) { return era, nil }
	waitFor(t, func() bool {
		return view.status.String() == "You are not signed in."
	})
	test.Tap(view.choose)
	waitFor(t, func() bool {
		return view.notice.Text == "that is one game folder; choose the folder that contains _classic_era_ or _forever_" &&
			view.folder == ""
	})
}

func TestWatchLineKeepsTheAddonTime(t *testing.T) {
	if watchLineKind("Westfall/Daklulim: stored 1, left out 0.") != watchLineQuiet {
		t.Fatal("upload tally")
	}

	if watchLineKind("Wrote 6 quests. A /reload loads them.") != watchLineInbox {
		t.Fatal("inbox write")
	}

	if watchLineKind("the site could not be reached") != watchLineNotice {
		t.Fatal("error")
	}

	line := updatedAddonLine(time.Date(2026, 11, 27, 13, 8, 5, 0, time.Local))
	if line != "Updated addon at 1:08:05 PM." {
		t.Fatalf("line %q", line)
	}
}

func TestWindowStartsWhenYouSignIn(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	root := t.TempDir()
	application := test.NewApp()
	defer application.Quit()

	view := newView(application, "http://127.0.0.1:9", t.TempDir(), root)
	view.window.Show()
	waitFor(t, func() bool {
		return view.status.String() == "You are not signed in."
	})
	if view.startup.Checked {
		t.Fatal("startup began checked")
	}

	test.Tap(view.startup)
	on, err := StartupOn(root)
	if err != nil || !on || !view.startup.Checked {
		t.Fatalf("on %v checked %v err %v", on, view.startup.Checked, err)
	}

	test.Tap(view.startup)
	on, err = StartupOn(root)
	if err != nil || on || view.startup.Checked {
		t.Fatalf("on %v checked %v err %v", on, view.startup.Checked, err)
	}
}

func TestWindowInstallsEachAddon(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	archive := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body bytes.Buffer
		zw := zip.NewWriter(&body)
		for name, text := range map[string]string{
			"forevermaker-addon-main/ForeverMaker/ForeverMaker.toc": "## Version: 0.2.0\n",
			"forevermaker-addon-main/ForeverMaker/InboxData.lua":    "ForeverMakerInbox = {}\n",
		} {
			entry, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}

			if _, err := entry.Write([]byte(text)); err != nil {
				t.Fatal(err)
			}
		}

		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}

		w.Write(body.Bytes())
	}))
	defer archive.Close()

	version := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("## Version: 0.2.0\n"))
	}))
	defer version.Close()

	oldArchive, oldVersion := addon.ArchiveURL, addon.VersionURL
	addon.ArchiveURL = archive.URL
	addon.VersionURL = version.URL
	t.Cleanup(func() {
		addon.ArchiveURL = oldArchive
		addon.VersionURL = oldVersion
	})

	install := t.TempDir()
	if err := os.Mkdir(filepath.Join(install, "_classic_era_"), 0o755); err != nil {
		t.Fatal(err)
	}

	forever := filepath.Join(install, "_forever_", "Interface", "AddOns", "ForeverMaker")
	if err := os.MkdirAll(forever, 0o755); err != nil {
		t.Fatal(err)
	}

	kept := "ForeverMakerInbox = { saved = true }\n"
	if err := os.WriteFile(filepath.Join(forever, "InboxData.lua"), []byte(kept), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(forever, "ForeverMaker.toc"), []byte("## Version: 0.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	application := test.NewApp()
	defer application.Quit()
	view := newView(application, "http://127.0.0.1:9", t.TempDir(), "")
	view.window.Show()
	waitFor(t, func() bool {
		return view.status.String() == "You are not signed in."
	})

	view.folder = install
	view.showFolder()
	waitFor(t, func() bool {
		return view.classicButton.Visible() && view.classicButton.Text == "Install the add-on" &&
			view.foreverButton.Visible() && view.foreverButton.Text == "Update the add-on" &&
			view.classicStatus.Text == "Not installed." &&
			view.classicStatus.Importance == widget.DangerImportance &&
			view.foreverStatus.Importance == widget.WarningImportance
	})

	test.Tap(view.classicButton)
	waitFor(t, func() bool {
		return view.classicStatus.Text == "Up to date, 0.2.0." && !view.classicButton.Visible()
	})

	test.Tap(view.foreverButton)
	waitFor(t, func() bool {
		return view.foreverStatus.Text == "Up to date, 0.2.0." && !view.foreverButton.Visible() &&
			view.classicStatus.Importance == widget.SuccessImportance &&
			view.foreverStatus.Importance == widget.SuccessImportance
	})

	got, err := os.ReadFile(filepath.Join(forever, "InboxData.lua"))
	if err != nil || string(got) != kept {
		t.Fatalf("inbox %q err %v", got, err)
	}
}

func accountLinkIs(text *widget.RichText, name, page string) bool {
	for _, segment := range text.Segments {
		link, ok := segment.(*nameLink)
		if !ok || link.URL == nil {
			continue
		}

		shown := link.Visual().(*fyne.Container).Objects[0].(*widget.Hyperlink)
		return link.Text == name && link.URL.String() == page && shown.TextStyle.Bold
	}

	return false
}

func richText(text *widget.RichText) string {
	if text == nil || len(text.Segments) == 0 {
		return ""
	}

	return text.Segments[0].Textual()
}

func waitFor(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if ready() {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("timed out")
}
