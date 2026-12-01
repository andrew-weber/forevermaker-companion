package addon

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectAndLines(t *testing.T) {
	install := t.TempDir()
	if err := os.Mkdir(filepath.Join(install, "_classic_era_"), 0o755); err != nil {
		t.Fatal(err)
	}

	forever := filepath.Join(install, "_forever_", "Interface", "AddOns", "ForeverMaker")
	if err := os.MkdirAll(forever, 0o755); err != nil {
		t.Fatal(err)
	}

	toc := "## Title: ForeverMaker\n## Version: 0.1.0\n"
	if err := os.WriteFile(filepath.Join(forever, "ForeverMaker.toc"), []byte(toc), 0o644); err != nil {
		t.Fatal(err)
	}

	states := Inspect(install)
	if len(states) != 2 || states[0].ID != Classic || states[1].ID != Forever {
		t.Fatalf("states %#v", states)
	}

	if states[0].InInstall != true || states[0].Installed || Line(states[0], "0.2.0", nil) != "Not installed." || Action(states[0], "0.2.0", nil) != "Install the add-on" {
		t.Fatalf("classic %#v", states[0])
	}

	if !states[1].Installed || states[1].Version != "0.1.0" {
		t.Fatalf("forever %#v", states[1])
	}

	if Line(states[1], "0.2.0", nil) != "Installed 0.1.0. Latest is 0.2.0." || Action(states[1], "0.2.0", nil) != "Update the add-on" {
		t.Fatal(Line(states[1], "0.2.0", nil))
	}

	if Line(states[1], "0.1.0", nil) != "Up to date, 0.1.0." || Action(states[1], "0.1.0", nil) != "" {
		t.Fatal("current")
	}

	if !NeedsUpdate("0.1.0", "0.1.1") || NeedsUpdate("0.2.0", "0.1.9") {
		t.Fatal("compare")
	}

	if Tone(states[0], "0.2.0", nil) != ToneMissing || Tone(states[1], "0.2.0", nil) != ToneUpdate || Tone(states[1], "0.1.0", nil) != ToneReady {
		t.Fatal("tone")
	}

	missing := Status{Name: "Forever"}
	if Line(missing, "0.2.0", nil) != "Not detected." || Tone(missing, "0.2.0", nil) != ToneAbsent || Action(missing, "0.2.0", nil) != "" {
		t.Fatal("absent")
	}
}

func TestInstallKeepsTheInbox(t *testing.T) {
	archive := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body bytes.Buffer
		zw := zip.NewWriter(&body)
		files := map[string]string{
			"forevermaker-addon-main/ForeverMaker/ForeverMaker.toc": "## Version: 0.2.0\n",
			"forevermaker-addon-main/ForeverMaker/Core.lua":         "print('ok')\n",
			"forevermaker-addon-main/ForeverMaker/InboxData.lua":    "ForeverMakerInbox = {}\n",
			"forevermaker-addon-main/README.md":                     "skip\n",
		}
		for name, text := range files {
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

	oldArchive, oldVersion := ArchiveURL, VersionURL
	ArchiveURL = archive.URL
	VersionURL = version.URL
	t.Cleanup(func() {
		ArchiveURL = oldArchive
		VersionURL = oldVersion
	})

	latest, err := Latest(t.Context())
	if err != nil || latest != "0.2.0" {
		t.Fatalf("latest %q err %v", latest, err)
	}

	install := t.TempDir()
	addonDir := filepath.Join(install, "_forever_", "Interface", "AddOns", "ForeverMaker")
	if err := os.MkdirAll(addonDir, 0o755); err != nil {
		t.Fatal(err)
	}

	kept := "-- kept\nForeverMakerInbox = { saved = true }\n"
	if err := os.WriteFile(filepath.Join(addonDir, "InboxData.lua"), []byte(kept), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(addonDir, "ForeverMaker.toc"), []byte("## Version: 0.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Install(t.Context(), install, Forever); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(addonDir, "InboxData.lua"))
	if err != nil || string(got) != kept {
		t.Fatalf("inbox %q err %v", got, err)
	}

	versionFile, err := ReadVersion(filepath.Join(addonDir, "ForeverMaker.toc"))
	if err != nil || versionFile != "0.2.0" {
		t.Fatalf("version %q err %v", versionFile, err)
	}

	core, err := os.ReadFile(filepath.Join(addonDir, "Core.lua"))
	if err != nil || string(core) != "print('ok')\n" {
		t.Fatalf("core %q err %v", core, err)
	}

	if _, err := os.Stat(filepath.Join(install, "_forever_", "Interface", "AddOns", "README.md")); !os.IsNotExist(err) {
		t.Fatal("readme was copied")
	}
}
