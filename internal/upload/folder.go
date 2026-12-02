package upload

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"forevermaker.local/companion/internal/auth"
)

// ErrNoFolder means this computer has no saved World of Warcraft folder yet.
var ErrNoFolder = errors.New("no game folder")

// ConfigPath is the saved game folder and website.
// It lives beside the session: %AppData%\forevermaker on Windows,
// ~/Library/Application Support/forevermaker on Mac, and ~/.config/forevermaker on Linux.
// FOREVERMAKER_CONFIG overrides it for tests.
func ConfigPath() (string, error) {
	if env := os.Getenv("FOREVERMAKER_CONFIG"); env != "" {
		return env, nil
	}

	dir, err := auth.ConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "config"), nil
}

// Update stores the values that were passed. A nil folder or site is left unchanged.
func Update(folder, site *string) (string, string, error) {
	settings, err := readSettings()
	if err != nil {
		return "", "", err
	}

	if folder != nil {
		absolute, err := gameFolder(*folder)
		if err != nil {
			return "", "", err
		}

		settings["wow"] = absolute
	}

	if site != nil {
		website, err := auth.ParseOrigin(*site)
		if err != nil {
			return "", "", err
		}

		settings["url"] = website
	}

	if err := writeSettings(settings); err != nil {
		return "", "", err
	}

	return settings["wow"], settings["url"], nil
}

// SaveGame remembers the World of Warcraft folder and keeps the saved website.
func SaveGame(folder string) error {
	absolute, err := gameFolder(folder)
	if err != nil {
		return err
	}

	settings, err := readSettings()
	if err != nil {
		return err
	}

	settings["wow"] = absolute

	return writeSettings(settings)
}

// SaveWatch remembers whether the window should keep watching.
func SaveWatch(on bool) error {
	settings, err := readSettings()
	if err != nil {
		return err
	}

	if on {
		settings["watch"] = "on"
	} else {
		delete(settings, "watch")
	}

	return writeSettings(settings)
}

// LoadWatch reads the saved watch choice. A missing choice is off.
func LoadWatch() (bool, error) {
	settings, err := readSettings()
	if err != nil {
		return false, err
	}

	return settings["watch"] == "on", nil
}

// SaveSynced remembers the last time a sync finished.
func SaveSynced(at time.Time) error {
	settings, err := readSettings()
	if err != nil {
		return err
	}

	settings["synced"] = at.Format(time.RFC3339)
	return writeSettings(settings)
}

// LoadSynced reads the last sync time. A missing or unreadable time is zero.
func LoadSynced() (time.Time, error) {
	settings, err := readSettings()
	if err != nil {
		return time.Time{}, err
	}

	if settings["synced"] == "" {
		return time.Time{}, nil
	}

	at, err := time.Parse(time.RFC3339, settings["synced"])
	if err != nil {
		return time.Time{}, nil
	}

	return at, nil
}

// LoadGame reads the World of Warcraft folder from the user config directory.
func LoadGame() (string, error) {
	settings, err := readSettings()
	if err != nil {
		return "", err
	}

	if settings["wow"] == "" {
		return "", ErrNoFolder
	}

	return settings["wow"], nil
}

// Origin is the website for this run.
// FOREVERMAKER_ORIGIN wins, then the saved website, then the public site.
func Origin() (string, error) {
	if os.Getenv("FOREVERMAKER_ORIGIN") != "" {
		return auth.ResolveOrigin(""), nil
	}

	saved, err := LoadSite()
	if err != nil {
		return "", err
	}

	return auth.ResolveOrigin(saved), nil
}

// LoadSite reads the saved website. A missing file or url uses the public site.
func LoadSite() (string, error) {
	settings, err := readSettings()
	if err != nil {
		return "", err
	}

	return settings["url"], nil
}

func gameFolder(folder string) (string, error) {
	info, err := os.Stat(folder)
	if err != nil || !info.IsDir() {
		return "", errors.New("the World of Warcraft folder could not be read")
	}

	absolute, err := filepath.Abs(folder)
	if err != nil {
		return "", errors.New("the World of Warcraft folder could not be read")
	}

	if installRoot(absolute) {
		return absolute, nil
	}

	base := filepath.Base(absolute)
	if base == "_classic_era_" || base == "_forever_" {
		return "", errors.New("that is one game folder; choose the folder that contains _classic_era_ or _forever_")
	}

	return "", errors.New("choose the World of Warcraft folder that contains _classic_era_ or _forever_")
}

func installRoot(folder string) bool {
	return dirExists(filepath.Join(folder, "_classic_era_")) || dirExists(filepath.Join(folder, "_forever_"))
}

func readSettings() (map[string]string, error) {
	settings := map[string]string{}
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	if os.Getenv("FOREVERMAKER_CONFIG") == "" {
		if err := adoptHomeFile(path); err != nil {
			return nil, err
		}
	}

	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settings, nil
	}

	if err != nil {
		return nil, err
	}

	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		key, value, ok := strings.Cut(line, "=")
		if !ok || (key != "wow" && key != "url" && key != "watch" && key != "synced") {
			continue
		}

		settings[key] = strings.TrimSpace(value)
	}

	return settings, nil
}

func writeSettings(settings map[string]string) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	var body strings.Builder
	if settings["wow"] != "" {
		fmt.Fprintf(&body, "wow=%s\n", settings["wow"])
	}

	if settings["url"] != "" {
		fmt.Fprintf(&body, "url=%s\n", settings["url"])
	}

	if settings["watch"] == "on" {
		fmt.Fprintf(&body, "watch=on\n")
	}

	if settings["synced"] != "" {
		fmt.Fprintf(&body, "synced=%s\n", settings["synced"])
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}

	_, writeErr := file.WriteString(body.String())
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}

	if err := os.Chmod(path, 0o600); err != nil {
		return err
	}

	return closeErr
}

func adoptHomeFile(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	old := filepath.Join(home, ".forevermaker.config")
	body, err := os.ReadFile(old)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	_, writeErr := file.Write(body)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}

	if closeErr != nil {
		return closeErr
	}

	if err := os.Chmod(path, 0o600); err != nil {
		return err
	}

	return os.Remove(old)
}

func wtfRoots(game string) ([]string, error) {
	info, err := os.Stat(game)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("the World of Warcraft folder could not be read")
	}

	var roots []string
	if dirExists(filepath.Join(game, "Account")) {
		roots = append(roots, game)
	}

	entries, err := os.ReadDir(game)
	if err != nil {
		return nil, fmt.Errorf("the World of Warcraft folder could not be read")
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		candidate := filepath.Join(game, entry.Name())
		if entry.Name() == "WTF" {
			candidate = filepath.Join(game, "WTF")
		} else {
			candidate = filepath.Join(candidate, "WTF")
		}

		if dirExists(filepath.Join(candidate, "Account")) {
			roots = append(roots, candidate)
		}
	}

	return roots, nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
