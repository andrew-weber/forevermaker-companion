package upload

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"forevermaker.local/companion/internal/auth"
)

func TestWatchUploadsWhenACharacterFileChanges(t *testing.T) {
	dir := t.TempDir()
	if err := auth.Save(dir, auth.Session{Token: strings.Repeat("f", 43), ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	game := t.TempDir()
	file := filepath.Join(game, "Account", "PLAYER", "Westfall", "Daklulim", "SavedVariables", "ForeverMaker.lua")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(file, []byte("ForeverMakerDB = {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	posts := 0
	seen := ""
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/quests/accepted" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"quests":[]}`))
			return
		}

		var body struct {
			SavedVariables string `json:"savedVariables"`
		}
		if r.Header.Get("Authorization") != "Bearer "+strings.Repeat("f", 43) || json.NewDecoder(r.Body).Decode(&body) != nil {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}

		mu.Lock()
		posts++
		seen = body.SavedVariables
		mu.Unlock()
		_, _ = w.Write([]byte(`{"stored":[{}],"skipped":[]}`))
	}))
	t.Cleanup(site.Close)

	ctx, cancel := context.WithCancel(context.Background())
	var output bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- Watch(ctx, site.URL, dir, game, 20*time.Millisecond, nil, &output, nil)
	}()

	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return posts >= 1
	})

	if err := os.WriteFile(file, []byte("ForeverMakerDB = { changed = true }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return posts >= 2 && seen == "ForeverMakerDB = { changed = true }\n"
	})

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("watch did not stop")
	}

	text := output.String()
	if !strings.Contains(text, "Watching "+game+"\n") || !strings.Contains(text, "Westfall/Daklulim: stored 1, left out 0.\n") || !strings.HasSuffix(text, "Stopped.\n") {
		t.Fatalf("output %q", text)
	}
}

func TestWatchChecksAcceptedQuestsWhenRIsPressed(t *testing.T) {
	dir := t.TempDir()
	if err := auth.Save(dir, auth.Session{Token: strings.Repeat("f", 43), ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	game := t.TempDir()
	addon := filepath.Join(game, "Interface", "AddOns", "ForeverMaker")
	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(addon, "ForeverMaker.toc"), []byte("## Title: ForeverMaker\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	gets := 0
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/quests/accepted" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		mu.Lock()
		gets++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"quests":[{"game":"classic","import":"!FM:1!\nid k3J8aQ_z\nrev 1\n","name":"Daklulim","realm":"Westfall"}]}`))
	}))
	t.Cleanup(site.Close)

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = reader.Close()
		_ = writer.Close()
	})

	ctx, cancel := context.WithCancel(context.Background())
	var output bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- Watch(ctx, site.URL, dir, game, time.Hour, reader, &output, nil)
	}()

	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return gets >= 1
	})

	if _, err := writer.Write([]byte("xR")); err != nil {
		t.Fatal(err)
	}

	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return gets >= 2
	})

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("watch did not stop")
	}

	body, err := os.ReadFile(filepath.Join(addon, "InboxData.lua"))
	if err != nil || !strings.Contains(string(body), "k3J8aQ_z") {
		t.Fatalf("inbox %q err %v", body, err)
	}

	if strings.Count(output.String(), "Wrote 1 quest. A /reload loads it.\n") != 2 {
		t.Fatalf("output %q", output.String())
	}
}

func TestWatchKeepsCheckingQuestsWhenUploadFails(t *testing.T) {
	dir := t.TempDir()
	if err := auth.Save(dir, auth.Session{Token: strings.Repeat("f", 43), ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	game := t.TempDir()
	addon := filepath.Join(game, "Interface", "AddOns", "ForeverMaker")
	file := filepath.Join(game, "Account", "PLAYER", "Westfall", "Daklulim", "SavedVariables", "ForeverMaker.lua")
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

	var mu sync.Mutex
	gets := 0
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/quests/accepted" {
			mu.Lock()
			gets++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"quests":[{"game":"classic","import":"!FM:1!\nid k3J8aQ_z\nrev 1\n","name":"Daklulim","realm":"Westfall"}]}`))
			return
		}

		http.Error(w, "no", http.StatusInternalServerError)
	}))
	t.Cleanup(site.Close)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Watch(ctx, site.URL, dir, game, 20*time.Millisecond, nil, io.Discard, nil)
	}()

	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return gets >= 2
	})

	body, err := os.ReadFile(filepath.Join(addon, "InboxData.lua"))
	if err != nil || !strings.Contains(string(body), "k3J8aQ_z") {
		t.Fatalf("inbox %q err %v", body, err)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("watch did not stop")
	}
}

func TestWatchSyncsWhenAsked(t *testing.T) {
	dir := t.TempDir()
	if err := auth.Save(dir, auth.Session{Token: strings.Repeat("f", 43), ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	game := t.TempDir()
	addon := filepath.Join(game, "Interface", "AddOns", "ForeverMaker")
	file := filepath.Join(game, "WTF", "Account", "PLAYER", "Westfall", "Daklulim", "SavedVariables", "ForeverMaker.lua")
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

	var mu sync.Mutex
	gets := 0
	posts := 0
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/api/quests/accepted":
			gets++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"quests":[]}`))
		case "/api/quests/completions":
			posts++
			_, _ = w.Write([]byte(`{"stored":[{}],"skipped":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(site.Close)

	ctx, cancel := context.WithCancel(context.Background())
	syncNow := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		done <- Watch(ctx, site.URL, dir, game, time.Hour, nil, io.Discard, syncNow)
	}()

	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return gets >= 1 && posts >= 1
	})

	syncNow <- struct{}{}
	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return gets >= 2 && posts >= 1
	})

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("watch did not stop")
	}
}

func waitFor(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if ready() {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("timed out")
}
