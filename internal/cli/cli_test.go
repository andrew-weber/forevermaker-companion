package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLoginThenWhoami(t *testing.T) {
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
	t.Setenv("FOREVERMAKER_ORIGIN", "http://evil.example")
	var output bytes.Buffer
	err := Run([]string{"whoami"}, &output, &output, t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "localhost") {
		t.Fatalf("error: %v", err)
	}
}

func TestHelpNamesTheSignInCommands(t *testing.T) {
	var output bytes.Buffer
	if err := Run([]string{"--help"}, &output, &output, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}

	text := output.String()
	for _, word := range []string{"login", "whoami", "logout", "https://forevermaker.xyz"} {
		if !strings.Contains(text, word) {
			t.Fatalf("help missing %s:\n%s", word, text)
		}
	}
}
