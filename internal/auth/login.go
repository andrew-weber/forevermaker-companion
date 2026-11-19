package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

const (
	connectPath = "/cli/connect"
	tokenPath   = "/api/cli/token"
	loginWait   = 2 * time.Minute
)

// Opener opens the approval page. Tests replace it.
type Opener func(url string) error

// LoginOptions configures one browser sign-in.
type LoginOptions struct {
	Origin  string
	Dir     string
	Open    Opener
	Timeout time.Duration
	Stdout  io.Writer
	Now     func() time.Time
}

// Login listens on localhost, opens the website, and stores the session from a one-time code.
func Login(ctx context.Context, opts LoginOptions) error {
	origin, err := ParseOrigin(opts.Origin)
	if err != nil {
		return err
	}

	verifier, challenge, err := codePair()
	if err != nil {
		return err
	}

	state, err := randomText()
	if err != nil {
		return err
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = loginWait
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	redirect, results, server, err := listen(state)
	if err != nil {
		return err
	}

	defer func() {
		shutdown, stop := context.WithTimeout(context.Background(), 2*time.Second)
		defer stop()
		_ = server.Shutdown(shutdown)
	}()

	approval, err := approvalURL(origin, challenge, state, redirect)
	if err != nil {
		return err
	}

	fmt.Fprintf(opts.Stdout, "Visit this page to approve the sign-in:\n%s\n\nWaiting for the browser.\n", approval)

	open := opts.Open
	if open == nil {
		open = OpenBrowser
	}

	go func() {
		_ = open(approval)
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("sign-in timed out")
	case result := <-results:
		if result.err != nil {
			return result.err
		}

		session, err := exchange(ctx, origin, result.code, verifier, redirect)
		if err != nil {
			return err
		}

		if err := Save(opts.Dir, session); err != nil {
			return err
		}

		fmt.Fprintln(opts.Stdout, "You are signed in.")

		return nil
	}
}

type callback struct {
	code string
	err  error
}

func listen(state string) (string, <-chan callback, *http.Server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, nil, err
	}

	results := make(chan callback, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || len(r.RequestURI) > 2048 {
			http.Error(w, "sign-in did not finish", http.StatusBadRequest)
			return
		}

		query := r.URL.Query()
		got := query.Get("state")
		code := query.Get("code")

		if subtle.ConstantTimeCompare([]byte(got), []byte(state)) != 1 || code == "" || len(code) > 128 {
			send(results, callback{err: fmt.Errorf("sign-in did not finish")})
			http.Error(w, "sign-in did not finish", http.StatusBadRequest)
			return
		}

		send(results, callback{code: code})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!DOCTYPE html><meta charset=\"utf-8\"><title>ForeverMaker</title><p>You are signed in. You can close this window.</p>")
	})

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}

	go func() {
		_ = server.Serve(listener)
	}()

	return "http://" + listener.Addr().String() + "/callback", results, server, nil
}

func send(results chan<- callback, result callback) {
	select {
	case results <- result:
	default:
	}
}

func approvalURL(origin, challenge, state, redirect string) (string, error) {
	parsed, err := url.Parse(origin + connectPath)
	if err != nil {
		return "", err
	}

	query := parsed.Query()
	query.Set("state", state)
	query.Set("code_challenge", challenge)
	query.Set("code_challenge_method", "S256")
	query.Set("redirect_uri", redirect)
	parsed.RawQuery = query.Encode()

	return parsed.String(), nil
}

func exchange(ctx context.Context, origin, code, verifier, redirect string) (Session, error) {
	body, err := json.Marshal(map[string]string{
		"code":         code,
		"codeVerifier": verifier,
		"redirectUri":  redirect,
	})
	if err != nil {
		return Session{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, origin+tokenPath, bytes.NewReader(body))
	if err != nil {
		return Session{}, err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}

	response, err := client.Do(request)
	if err != nil {
		return Session{}, fmt.Errorf("the site could not be reached")
	}

	defer response.Body.Close()

	limited := io.LimitReader(response.Body, 4096)
	payload, err := io.ReadAll(limited)
	if err != nil {
		return Session{}, fmt.Errorf("the site returned an unusable session")
	}

	if response.StatusCode != http.StatusOK {
		return Session{}, fmt.Errorf("the site did not sign you in")
	}

	var session Session
	if err := json.Unmarshal(payload, &session); err != nil {
		return Session{}, fmt.Errorf("the site returned an unusable session")
	}

	return session, nil
}

func codePair() (string, string, error) {
	verifier, err := randomText()
	if err != nil {
		return "", "", err
	}

	sum := sha256.Sum256([]byte(verifier))

	return verifier, base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func randomText() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}
