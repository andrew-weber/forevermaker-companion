package addon

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// Classic is World of Warcraft Classic Era.
	Classic = "classic"
	// Forever is WoW Forever.
	Forever = "forever"
)

// VersionURL is the addon version file on GitHub. Tests replace it.
var VersionURL = "https://raw.githubusercontent.com/andrew-weber/forevermaker-addon/main/ForeverMaker/ForeverMaker.toc"

// ArchiveURL is the addon source archive on GitHub. Tests replace it.
var ArchiveURL = "https://codeload.github.com/andrew-weber/forevermaker-addon/zip/refs/heads/main"

// Game is one World of Warcraft flavor inside an install.
type Game struct {
	ID   string
	Name string
	Dir  string
}

// Games are the two installs the window checks, Classic first.
func Games() []Game {
	return []Game{
		{ID: Classic, Name: "Classic", Dir: "_classic_era_"},
		{ID: Forever, Name: "Forever", Dir: "_forever_"},
	}
}

// GameByID returns one of the known games.
func GameByID(id string) (Game, bool) {
	for _, game := range Games() {
		if game.ID == id {
			return game, true
		}
	}

	return Game{}, false
}

// Status is whether one game has the addon, and which version.
type Status struct {
	ID        string
	Name      string
	InInstall bool
	Installed bool
	Version   string
}

// Inspect reads both games under a World of Warcraft install.
// An empty install reports both games as missing.
func Inspect(install string) []Status {
	games := Games()
	out := make([]Status, len(games))
	for i, game := range games {
		out[i] = inspectGame(install, game)
	}

	return out
}

func inspectGame(install string, game Game) Status {
	status := Status{ID: game.ID, Name: game.Name}
	if install == "" || !dirExists(filepath.Join(install, game.Dir)) {
		return status
	}

	status.InInstall = true
	version, err := ReadVersion(filepath.Join(install, game.Dir, "Interface", "AddOns", "ForeverMaker", "ForeverMaker.toc"))
	if err != nil {
		return status
	}

	status.Installed = true
	status.Version = version
	return status
}

// ReadVersion reads the ## Version line from an addon toc file.
func ReadVersion(path string) (string, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## Version:") {
			version := strings.TrimSpace(strings.TrimPrefix(line, "## Version:"))
			if version != "" {
				return version, nil
			}
		}
	}

	return "", errors.New("the addon does not name a version")
}

// Latest reads the addon version published on GitHub.
func Latest(ctx context.Context) (string, error) {
	body, status, err := get(ctx, VersionURL)
	if err != nil {
		return "", err
	}

	if status != http.StatusOK {
		return "", errors.New("the latest addon could not be read")
	}

	version, err := versionFromTOC(body)
	if err != nil {
		return "", errors.New("the latest addon could not be read")
	}

	return version, nil
}

func versionFromTOC(body []byte) (string, error) {
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## Version:") {
			version := strings.TrimSpace(strings.TrimPrefix(line, "## Version:"))
			if version != "" {
				return version, nil
			}
		}
	}

	return "", errors.New("the addon does not name a version")
}

// NeedsUpdate reports that the installed addon is older than the published one.
func NeedsUpdate(installed, latest string) bool {
	return compare(installed, latest) < 0
}

// Install downloads the addon from GitHub and copies it into one game.
// An existing InboxData.lua is left in place, because the companion writes that file.
func Install(ctx context.Context, install, id string) error {
	game, ok := GameByID(id)
	if !ok {
		return errors.New("that game is not known")
	}

	if !dirExists(filepath.Join(install, game.Dir)) {
		return fmt.Errorf("%s is not in this install", game.Name)
	}

	body, status, err := get(ctx, ArchiveURL)
	if err != nil {
		return err
	}

	if status != http.StatusOK {
		return errors.New("the addon could not be downloaded")
	}

	files, err := addonFiles(body)
	if err != nil {
		return err
	}

	dest := filepath.Join(install, game.Dir, "Interface", "AddOns", "ForeverMaker")
	if err := place(dest, files); err != nil {
		return err
	}

	return nil
}

// Line is the sentence under a game name.
func Line(status Status, latest string, latestErr error) string {
	if !status.InInstall {
		return "Not detected."
	}

	if !status.Installed {
		return "Not installed."
	}

	if latestErr != nil {
		return "Installed " + status.Version + ". The latest addon could not be read."
	}

	if latest == "" {
		return "Installed " + status.Version + "."
	}

	if NeedsUpdate(status.Version, latest) {
		return "Installed " + status.Version + ". Latest is " + latest + "."
	}

	return "Up to date, " + status.Version + "."
}

const (
	// ToneIdle is a check still waiting, or no game folder yet.
	ToneIdle = "idle"
	// ToneAbsent means that game folder is not in the chosen install.
	ToneAbsent = "absent"
	// ToneReady means the installed addon matches the published version.
	ToneReady = "ready"
	// ToneUpdate means an installed addon is older than the published version.
	ToneUpdate = "update"
	// ToneMissing means the game is there and ForeverMaker is not.
	ToneMissing = "missing"
)

// Tone picks the indicator for one game.
func Tone(status Status, latest string, latestErr error) string {
	if !status.InInstall {
		return ToneAbsent
	}

	if !status.Installed {
		return ToneMissing
	}

	if latestErr != nil || (latest != "" && NeedsUpdate(status.Version, latest)) {
		return ToneUpdate
	}

	if latest == "" {
		return ToneIdle
	}

	return ToneReady
}

// Action is the button label. An empty action hides the button.
func Action(status Status, latest string, latestErr error) string {
	if !status.InInstall {
		return ""
	}

	if !status.Installed {
		return "Install the add-on"
	}

	if latestErr != nil || (latest != "" && NeedsUpdate(status.Version, latest)) {
		return "Update the add-on"
	}

	return ""
}

func addonFiles(payload []byte) (map[string][]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return nil, errors.New("the addon download could not be read")
	}

	root := ""
	for _, file := range reader.File {
		name := filepath.ToSlash(file.Name)
		if strings.HasSuffix(name, "/ForeverMaker/ForeverMaker.toc") {
			root = strings.TrimSuffix(name, "ForeverMaker.toc")
			break
		}
	}

	if root == "" {
		return nil, errors.New("the addon download did not include ForeverMaker")
	}

	files := map[string][]byte{}
	for _, file := range reader.File {
		name := filepath.ToSlash(file.Name)
		if file.FileInfo().IsDir() || !strings.HasPrefix(name, root) {
			continue
		}

		rel := strings.TrimPrefix(name, root)
		if rel == "" || strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") {
			continue
		}

		opened, err := file.Open()
		if err != nil {
			return nil, errors.New("the addon download could not be read")
		}

		body, err := io.ReadAll(io.LimitReader(opened, 8<<20))
		opened.Close()
		if err != nil {
			return nil, errors.New("the addon download could not be read")
		}

		files[rel] = body
	}

	if _, ok := files["ForeverMaker.toc"]; !ok {
		return nil, errors.New("the addon download did not include ForeverMaker")
	}

	return files, nil
}

func place(dir string, files map[string][]byte) error {
	inbox, inboxErr := os.ReadFile(filepath.Join(dir, "InboxData.lua"))
	if inboxErr == nil {
		files["InboxData.lua"] = inbox
	}

	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return errors.New("the addon could not be installed")
	}

	tmp, err := os.MkdirTemp(parent, "ForeverMaker.new-*")
	if err != nil {
		return errors.New("the addon could not be installed")
	}

	for name, body := range files {
		path := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			os.RemoveAll(tmp)
			return errors.New("the addon could not be installed")
		}

		if err := os.WriteFile(path, body, 0o644); err != nil {
			os.RemoveAll(tmp)
			return errors.New("the addon could not be installed")
		}
	}

	old := dir + ".old"
	_ = os.RemoveAll(old)
	replaced := false
	if _, err := os.Stat(dir); err == nil {
		if err := os.Rename(dir, old); err != nil {
			os.RemoveAll(tmp)
			return errors.New("the addon could not be installed")
		}

		replaced = true
	}

	if err := os.Rename(tmp, dir); err != nil {
		if replaced {
			_ = os.Rename(old, dir)
		}

		os.RemoveAll(tmp)
		return errors.New("the addon could not be installed")
	}

	_ = os.RemoveAll(old)
	return nil
}

func get(ctx context.Context, url string) ([]byte, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, errors.New("the addon could not be downloaded")
	}

	request.Header.Set("User-Agent", "forevermaker")
	client := &http.Client{Timeout: 2 * time.Minute}
	response, err := client.Do(request)
	if err != nil {
		return nil, 0, errors.New("the addon could not be downloaded")
	}

	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 30<<20))
	if err != nil {
		return nil, response.StatusCode, errors.New("the addon could not be downloaded")
	}

	return body, response.StatusCode, nil
}

func compare(installed, latest string) int {
	have, haveOK := parseVersion(installed)
	want, wantOK := parseVersion(latest)
	if !haveOK {
		return -1
	}

	if !wantOK {
		return 1
	}

	for i := 0; i < 3; i++ {
		if have[i] > want[i] {
			return 1
		}

		if have[i] < want[i] {
			return -1
		}
	}

	return 0
}

func parseVersion(value string) ([3]int, bool) {
	var parsed [3]int
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(value), "v"), ".")
	if len(parts) != 3 {
		return parsed, false
	}

	for i, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return parsed, false
		}

		parsed[i] = number
	}

	return parsed, true
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
