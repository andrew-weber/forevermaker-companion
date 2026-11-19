package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

var tokenPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// Session is the product session the website returns after a one-time code is traded.
type Session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// ConfigDir is the per-user directory that holds the saved session.
func ConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, "forevermaker"), nil
}

func sessionPath(dir string) string {
	return filepath.Join(dir, "session.json")
}

// Save writes the session for this user only.
func Save(dir string, session Session) error {
	if !tokenPattern.MatchString(session.Token) || session.ExpiresAt.IsZero() {
		return fmt.Errorf("the site returned an unusable session")
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	body, err := json.Marshal(session)
	if err != nil {
		return err
	}

	path := sessionPath(dir)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}

	_, writeErr := file.Write(append(body, '\n'))
	closeErr := file.Close()

	if writeErr != nil {
		return writeErr
	}

	if err := os.Chmod(path, 0o600); err != nil {
		return err
	}

	return closeErr
}

// Load reads the saved session. A missing file is ErrNotSignedIn.
func Load(dir string) (Session, error) {
	body, err := os.ReadFile(sessionPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return Session{}, ErrNotSignedIn
	}

	if err != nil {
		return Session{}, err
	}

	var session Session
	if err := json.Unmarshal(body, &session); err != nil || !tokenPattern.MatchString(session.Token) {
		return Session{}, fmt.Errorf("the saved session is unusable")
	}

	return session, nil
}

// Clear removes the saved session. A missing file is success.
func Clear(dir string) error {
	err := os.Remove(sessionPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return err
}

// ErrNotSignedIn means this computer has no saved session.
var ErrNotSignedIn = errors.New("you are not authenticated")
