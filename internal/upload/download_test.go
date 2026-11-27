package upload

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"forevermaker.local/companion/internal/auth"
)

func TestDownloadWritesTheAddonInbox(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/quests/accepted" || r.Header.Get("Authorization") == "" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"quests":[{"game":"classic","import":"!FM:1!\nid k3J8aQ_z\nrev 1\n","name":"Daklulim","realm":"Westfall"}]}`))
	}))
	t.Cleanup(site.Close)

	dir := t.TempDir()
	if err := auth.Save(dir, auth.Session{Token: strings.Repeat("a", 43), ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	addon := filepath.Join(root, "Interface", "AddOns", "ForeverMaker")
	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(addon, "ForeverMaker.toc"), []byte("## Title: ForeverMaker\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var output strings.Builder
	if err := Download(context.Background(), site.URL, dir, root, &output); err != nil {
		t.Fatal(err)
	}

	if output.String() != "Wrote 1 quest. A /reload loads it.\n" {
		t.Fatalf("output %q", output.String())
	}

	body, err := os.ReadFile(filepath.Join(addon, "InboxData.lua"))
	if err != nil || !strings.Contains(string(body), `game = "classic"`) || !strings.Contains(string(body), "k3J8aQ_z") {
		t.Fatalf("inbox %q err %v", body, err)
	}
}
