package desktop

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAccountLine(t *testing.T) {
	if (Account{}).Line() != "You are not signed in." {
		t.Fatal((Account{}).Line())
	}

	if (Account{SignedIn: true}).Line() != "You are signed in." {
		t.Fatal((Account{SignedIn: true}).Line())
	}

	named := Account{SignedIn: true, Name: "Drew"}
	if named.Line() != "You are signed in as Drew." {
		t.Fatal(named.Line())
	}
}

func TestSignInThenSignOut(t *testing.T) {
	site, approve := site(t)
	defer site.Close()

	dir := t.TempDir()
	account, err := SignIn(context.Background(), site.URL, dir, approve)
	if err != nil {
		t.Fatal(err)
	}

	if account.Line() != "You are signed in as Drew." {
		t.Fatalf("line %q", account.Line())
	}

	account, err = Refresh(context.Background(), site.URL, dir)
	if err != nil {
		t.Fatal(err)
	}

	if account.Name != "Drew" {
		t.Fatalf("name %q", account.Name)
	}

	account, err = SignOut(context.Background(), site.URL, dir)
	if err != nil {
		t.Fatal(err)
	}

	if account.Line() != "You are not signed in." {
		t.Fatalf("line %q", account.Line())
	}
}

func TestSignInRejectsAMismatchedState(t *testing.T) {
	dir := t.TempDir()
	account, err := SignIn(context.Background(), "http://127.0.0.1:9", dir, func(page string) error {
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

	if account.SignedIn {
		t.Fatal("mismatched state signed in")
	}
}

func site(t *testing.T) (*httptest.Server, func(string) error) {
	t.Helper()
	return authSite(t, nil, nil)
}

func countingSite(t *testing.T, mu *sync.Mutex, gets *int) (*httptest.Server, func(string) error) {
	t.Helper()
	return authSite(t, mu, gets)
}

func authSite(t *testing.T, mu *sync.Mutex, gets *int) (*httptest.Server, func(string) error) {
	t.Helper()
	token := strings.Repeat("a", 43)
	var challenge string
	var redirect string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

			_ = json.NewEncoder(w).Encode(map[string]string{"displayName": "Drew"})
		case "/api/quests/accepted":
			if mu != nil {
				mu.Lock()
				*gets++
				mu.Unlock()
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"quests":[]}`))
		case "/api/quests/completions":
			if r.Header.Get("Authorization") != "Bearer "+token {
				http.Error(w, "no", http.StatusUnauthorized)
				return
			}

			_, _ = w.Write([]byte(`{"stored":[{}],"skipped":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))

	approve := func(page string) error {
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
	}

	return server, approve
}
