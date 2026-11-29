package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"forevermaker.local/companion/internal/auth"
	"forevermaker.local/companion/internal/update"
)

func TestVersion(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	previous := version
	version = "v0.1.0"
	t.Cleanup(func() { version = previous })

	var output bytes.Buffer
	if err := Run([]string{"--version"}, &output, &output, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}

	if output.String() != "forevermaker version v0.1.0\n" {
		t.Fatalf("version: %q", output.String())
	}
}

func TestUpdateCommand(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	payload := []byte("released-program")
	program := filepath.Join(t.TempDir(), "forevermaker")
	if err := os.WriteFile(program, []byte("old-program"), 0o755); err != nil {
		t.Fatal(err)
	}

	sum := sha256.Sum256(payload)
	name := "forevermaker-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.1.1",
				"assets": []map[string]string{
					{"name": name, "browser_download_url": "http://" + r.Host + "/file"},
					{"name": "SHA256SUMS", "browser_download_url": "http://" + r.Host + "/sums"},
				},
			})
		case "/file":
			_, _ = w.Write(payload)
		case "/sums":
			_, _ = io.WriteString(w, hex.EncodeToString(sum[:])+"  "+name+"\n")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	previousURL := update.ReleaseURL
	previousPath := update.ProgramPath
	previousVersion := version
	update.ReleaseURL = server.URL + "/latest"
	update.ProgramPath = program
	version = "v0.1.0"
	t.Cleanup(func() {
		update.ReleaseURL = previousURL
		update.ProgramPath = previousPath
		version = previousVersion
	})

	var output bytes.Buffer
	if err := Run([]string{"update"}, &output, &output, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), "Updated this program to v0.1.1.") {
		t.Fatalf("output: %q", output.String())
	}

	got, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(payload) {
		t.Fatalf("program: %q", got)
	}
}

func TestLoginThenWhoami(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	token := strings.Repeat("a", 43)
	var challenge string
	var redirect string
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/cli/token":
			var body struct {
				Code         string `json:"code"`
				CodeVerifier string `json:"codeVerifier"`
				RedirectURI  string `json:"redirectUri"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Code != "one-time" || body.RedirectURI != redirect {
				http.Error(w, "no", http.StatusBadRequest)
				return
			}

			sum := sha256.Sum256([]byte(body.CodeVerifier))
			if base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
				http.Error(w, "no", http.StatusBadRequest)
				return
			}

			_ = json.NewEncoder(w).Encode(map[string]string{
				"token":     token,
				"expiresAt": time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
			})
		case "/api/me":
			if r.Header.Get("Authorization") != "Bearer "+token {
				http.Error(w, "no", http.StatusUnauthorized)
				return
			}

			_ = json.NewEncoder(w).Encode(map[string]string{
				"kind":        "account",
				"displayName": "Drew",
				"userId":      "11111111-1111-4111-8111-111111111111",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()

	dir := t.TempDir()
	var output bytes.Buffer
	err := Run([]string{"login", "--origin", site.URL}, &output, &output, dir, func(page string) error {
		parsed, err := url.Parse(page)
		if err != nil {
			return err
		}

		challenge = parsed.Query().Get("code_challenge")
		redirect = parsed.Query().Get("redirect_uri")
		callback, err := url.Parse(redirect)
		if err != nil {
			return err
		}

		query := callback.Query()
		query.Set("code", "one-time")
		query.Set("state", parsed.Query().Get("state"))
		callback.RawQuery = query.Encode()
		response, err := http.Get(callback.String())
		if err != nil {
			return err
		}

		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, response.Body)

		if response.StatusCode != http.StatusOK {
			t.Errorf("callback status %d", response.StatusCode)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), "You are signed in.") {
		t.Fatalf("login output: %s", output.String())
	}

	info, err := os.Stat(dir + "/session.json")
	if err != nil {
		t.Fatal(err)
	}

	if info.Mode().Perm() != 0o600 {
		t.Fatalf("session mode %o", info.Mode().Perm())
	}

	body, err := os.ReadFile(dir + "/session.json")
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(body), "11111111") {
		t.Fatal("session file kept an account id")
	}

	output.Reset()
	if err := Run([]string{"whoami", "--origin", site.URL}, &output, &output, dir, nil); err != nil {
		t.Fatal(err)
	}

	if output.String() != "You are authenticated as Drew.\n" {
		t.Fatalf("whoami output: %q", output.String())
	}

	output.Reset()
	if err := Run([]string{"logout"}, &output, &output, dir, nil); err != nil {
		t.Fatal(err)
	}

	output.Reset()
	if err := Run([]string{"whoami", "--origin", site.URL}, &output, &output, dir, nil); err != nil {
		t.Fatal(err)
	}

	if output.String() != "You are not authenticated.\n" {
		t.Fatalf("signed-out output: %q", output.String())
	}
}

func TestLoginRejectsAMismatchedState(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	dir := t.TempDir()
	var output bytes.Buffer
	err := Run([]string{"login", "--origin", "http://127.0.0.1:9"}, &output, &output, dir, func(page string) error {
		parsed, err := url.Parse(page)
		if err != nil {
			return err
		}

		callback, err := url.Parse(parsed.Query().Get("redirect_uri"))
		if err != nil {
			return err
		}

		query := callback.Query()
		query.Set("code", "one-time")
		query.Set("state", "wrong")
		callback.RawQuery = query.Encode()
		response, err := http.Get(callback.String())
		if err != nil {
			return err
		}

		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, response.Body)

		return nil
	})
	if err == nil {
		t.Fatal("expected sign-in to fail")
	}

	if _, statErr := os.Stat(dir + "/session.json"); !os.IsNotExist(statErr) {
		t.Fatal("mismatched state saved a session")
	}
}

func TestWhoamiRejectsPlainHTTPOffLocalhost(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	t.Setenv("FOREVERMAKER_ORIGIN", "http://evil.example")
	var output bytes.Buffer
	err := Run([]string{"whoami"}, &output, &output, t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "localhost") {
		t.Fatalf("error: %v", err)
	}
}

func TestUploadSendsACharacterFile(t *testing.T) {
	dir := t.TempDir()
	if err := auth.Save(dir, auth.Session{Token: strings.Repeat("b", 43), ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), ".forevermaker.config"))
	game := t.TempDir()
	character := filepath.Join(game, "_classic_era_", "WTF", "Account", "PLAYER", "Westfall", "Daklulim", "SavedVariables")
	if err := os.MkdirAll(character, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(character, "ForeverMaker.lua"), []byte("ForeverMakerDB = {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var seen string
	var posts int
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts++
		if r.URL.Path != "/api/quests/completions" || r.Header.Get("Authorization") != "Bearer "+strings.Repeat("b", 43) {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}

		var body struct {
			SavedVariables string `json:"savedVariables"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			http.Error(w, "no", http.StatusBadRequest)
			return
		}

		seen = body.SavedVariables
		_, _ = w.Write([]byte(`{"stored":[{}],"skipped":[]}`))
	}))
	t.Cleanup(site.Close)

	var output bytes.Buffer
	if err := Run([]string{"upload", "--wow", game, "--origin", site.URL}, &output, &output, dir, nil); err != nil {
		t.Fatal(err)
	}

	if seen != "ForeverMakerDB = {}\n" || posts != 1 || output.String() != "Westfall/Daklulim: stored 1, left out 0.\n" {
		t.Fatalf("seen %q posts %d output %q", seen, posts, output.String())
	}

	cache, err := os.ReadFile(filepath.Join(dir, "uploads.json"))
	if err != nil || strings.Contains(string(cache), strings.Repeat("b", 43)) {
		t.Fatalf("cache %q err %v", cache, err)
	}

	output.Reset()
	if err := Run([]string{"upload", "--origin", site.URL}, &output, &output, dir, nil); err != nil {
		t.Fatal(err)
	}

	if posts != 1 || output.String() != "No character files have changed.\n" {
		t.Fatalf("posts %d saved folder output %q", posts, output.String())
	}

	changed := filepath.Join(character, "ForeverMaker.lua")
	if err := os.WriteFile(changed, []byte("ForeverMakerDB = { changed = true }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	output.Reset()
	if err := Run([]string{"upload", "--origin", site.URL}, &output, &output, dir, nil); err != nil {
		t.Fatal(err)
	}

	if posts != 2 || seen != "ForeverMakerDB = { changed = true }\n" || output.String() != "Westfall/Daklulim: stored 1, left out 0.\n" {
		t.Fatalf("posts %d seen %q output %q", posts, seen, output.String())
	}
}

func TestSetupSavesTheDotfile(t *testing.T) {
	config := filepath.Join(t.TempDir(), ".forevermaker.config")
	t.Setenv("FOREVERMAKER_CONFIG", config)
	t.Setenv("FOREVERMAKER_ORIGIN", "")
	game := t.TempDir()
	if err := os.Mkdir(filepath.Join(game, "_classic_era_"), 0o755); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := Run([]string{"setup", "--wow", game}, &output, &output, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}

	body, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}

	absolute, err := filepath.Abs(game)
	if err != nil {
		t.Fatal(err)
	}

	text := string(body)
	if text != "wow="+absolute+"\n" {
		t.Fatalf("config %q", text)
	}

	output.Reset()
	if err := Run([]string{"setup", "--url", "http://localhost:3000"}, &output, &output, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}

	body, err = os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}

	text = string(body)
	if text != "wow="+absolute+"\nurl=http://localhost:3000\n" {
		t.Fatalf("config after url %q", text)
	}

	info, err := os.Stat(config)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v err %v", info.Mode().Perm(), err)
	}
}

func TestUploadStopsWhenWowWasNeverSet(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), ".forevermaker.config"))
	var output bytes.Buffer
	if err := Run([]string{"upload"}, &output, &output, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}

	if output.String() != "No World of Warcraft folder is saved. Run forevermaker setup --wow.\n" {
		t.Fatalf("output %q", output.String())
	}
}

func TestHelpNamesTheSignInCommands(t *testing.T) {
	t.Setenv("FOREVERMAKER_CONFIG", filepath.Join(t.TempDir(), "config"))
	var output bytes.Buffer
	if err := Run([]string{"--help"}, &output, &output, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}

	text := output.String()
	for _, word := range []string{"setup", "login", "whoami", "upload", "download", "watch", "logout", "https://forevermaker.xyz"} {
		if !strings.Contains(text, word) {
			t.Fatalf("help missing %s:\n%s", word, text)
		}
	}
}
