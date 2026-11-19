package upload

import (
	"bytes"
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

func TestSendRetriesWhenTheSiteRefuses(t *testing.T) {
	dir := t.TempDir()
	token := strings.Repeat("c", 43)
	if err := auth.Save(dir, auth.Session{Token: token, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	save := oneSave(t)
	calls := 0
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			http.Error(w, "no", http.StatusServiceUnavailable)
			return
		}

		_, _ = w.Write([]byte(`{"stored":[{}],"skipped":[]}`))
	}))
	t.Cleanup(site.Close)

	var output bytes.Buffer
	if err := Send(context.Background(), site.URL, dir, []Save{save}, &output); err == nil {
		t.Fatal("a refused upload was treated as saved")
	}

	if _, err := os.Stat(filepath.Join(dir, "uploads.json")); !os.IsNotExist(err) {
		t.Fatal("a refused upload was cached")
	}

	output.Reset()
	if err := Send(context.Background(), site.URL, dir, []Save{save}, &output); err != nil {
		t.Fatal(err)
	}

	if calls != 2 || output.String() != "Westfall/Daklulim: stored 1, left out 0.\n" {
		t.Fatalf("calls %d output %q", calls, output.String())
	}
}

func TestSendRepeatsForANewSession(t *testing.T) {
	dir := t.TempDir()
	save := oneSave(t)
	calls := 0
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"stored":[],"skipped":[]}`))
	}))
	t.Cleanup(site.Close)

	for _, token := range []string{strings.Repeat("d", 43), strings.Repeat("e", 43)} {
		if err := auth.Save(dir, auth.Session{Token: token, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}

		if err := Send(context.Background(), site.URL, dir, []Save{save}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
	}

	if calls != 2 {
		t.Fatalf("calls %d", calls)
	}
}

func oneSave(t *testing.T) Save {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ForeverMaker.lua")

	return Save{Path: path, Realm: "Westfall", Character: "Daklulim", Text: "ForeverMakerDB = {}\n"}
}
