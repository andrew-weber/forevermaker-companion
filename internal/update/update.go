package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ReleaseURL is the GitHub release this command reads.
// Tests point it at a stand-in server.
var ReleaseURL = "https://api.github.com/repos/andrew-weber/forevermaker-companion/releases/latest"

// ProgramPath is the file update replaces. Empty uses this process.
// Tests set it so the test program is left in place.
var ProgramPath string

// Apply downloads the latest command-line release for this operating system
// and architecture and replaces the running program when the release is newer.
func Apply(ctx context.Context, current, goos, goarch string, stdout io.Writer) error {
	return apply(ctx, current, goos, goarch, stdout, false)
}

// ApplyDesktop downloads the latest desktop window for this operating system
// and architecture and replaces the running window when the release is newer.
// On Mac the release file is a zip; the window inside it is what gets installed.
func ApplyDesktop(ctx context.Context, current, goos, goarch string, stdout io.Writer) error {
	return apply(ctx, current, goos, goarch, stdout, true)
}

// Available reports the latest release tag and whether it is newer than current
// for this operating system and architecture. desktop selects the window file.
func Available(ctx context.Context, current, goos, goarch string, desktop bool) (string, bool, error) {
	published, err := latestRelease(ctx)
	if err != nil {
		return "", false, err
	}

	if compare(current, published.TagName) != older {
		return published.TagName, false, nil
	}

	if assetURL(published.Assets, releaseAsset(desktop, goos, goarch)) == "" {
		return published.TagName, false, fmt.Errorf("this computer's release file is not in %s", published.TagName)
	}

	return published.TagName, true, nil
}

func apply(ctx context.Context, current, goos, goarch string, stdout io.Writer, desktop bool) error {
	published, err := latestRelease(ctx)
	if err != nil {
		return err
	}

	switch compare(current, published.TagName) {
	case newer:
		fmt.Fprintf(stdout, "This build is newer than the latest release, %s.\n", published.TagName)
		return nil
	case same:
		fmt.Fprintf(stdout, "You are up to date.\n")
		return nil
	}

	name := releaseAsset(desktop, goos, goarch)
	fileURL := assetURL(published.Assets, name)
	sumsURL := assetURL(published.Assets, "SHA256SUMS")
	if fileURL == "" || sumsURL == "" {
		return fmt.Errorf("this computer's release file is not in %s", published.TagName)
	}

	client := &http.Client{Timeout: 2 * time.Minute}
	payload, status, err := fetch(ctx, client, fileURL, false)
	if err != nil {
		return err
	}

	if status != http.StatusOK {
		return fmt.Errorf("the release file could not be downloaded")
	}

	sums, status, err := fetch(ctx, client, sumsURL, false)
	if err != nil {
		return err
	}

	if status != http.StatusOK {
		return fmt.Errorf("the release checksum could not be downloaded")
	}

	want, ok := checksum(string(sums), name)
	if !ok {
		return fmt.Errorf("the release checksum does not list %s", name)
	}

	sum := sha256.Sum256(payload)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), want) {
		return fmt.Errorf("the release file did not match its checksum")
	}

	if desktop {
		payload, err = desktopBinary(goos, payload)
		if err != nil {
			return err
		}
	}

	path, err := programPath()
	if err != nil {
		return err
	}

	if err := install(path, payload); err != nil {
		return err
	}

	if desktop {
		fmt.Fprintf(stdout, "Updated ForeverMaker to %s.\n", published.TagName)
		return nil
	}

	fmt.Fprintf(stdout, "Updated this program to %s.\n", published.TagName)

	return nil
}

func latestRelease(ctx context.Context) (release, error) {
	client := &http.Client{Timeout: 2 * time.Minute}
	body, status, err := fetch(ctx, client, ReleaseURL, true)
	if err != nil {
		return release{}, err
	}

	if status == http.StatusNotFound {
		return release{}, fmt.Errorf("no release is published")
	}

	if status != http.StatusOK {
		return release{}, fmt.Errorf("the latest release could not be read")
	}

	var published release
	if err := json.Unmarshal(body, &published); err != nil || published.TagName == "" {
		return release{}, fmt.Errorf("the latest release could not be read")
	}

	if _, ok := parseVersion(published.TagName); !ok {
		return release{}, fmt.Errorf("the latest release could not be read")
	}

	return published, nil
}

type release struct {
	TagName string  `json:"tag_name"`
	Assets  []asset `json:"assets"`
}

type asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func assetName(goos, goarch string) string {
	return releaseAsset(false, goos, goarch)
}

func releaseAsset(desktop bool, goos, goarch string) string {
	prefix := "forevermaker-"
	if desktop {
		prefix = "forevermaker-desktop-"
	}

	name := prefix + goos + "-" + goarch
	switch {
	case goos == "windows":
		name += ".exe"
	case desktop && goos == "darwin":
		name += ".zip"
	}

	return name
}

func desktopBinary(goos string, payload []byte) ([]byte, error) {
	if goos != "darwin" {
		return payload, nil
	}

	reader, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return nil, fmt.Errorf("the Mac release could not be read")
	}

	const want = "ForeverMaker.app/Contents/MacOS/forevermaker-desktop"
	for _, file := range reader.File {
		if file.Name != want {
			continue
		}

		opened, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("the Mac release could not be read")
		}

		binary, err := io.ReadAll(io.LimitReader(opened, 100<<20))
		opened.Close()
		if err != nil {
			return nil, fmt.Errorf("the Mac release could not be read")
		}

		if len(binary) == 0 {
			return nil, fmt.Errorf("the Mac release could not be read")
		}

		return binary, nil
	}

	return nil, fmt.Errorf("the Mac release did not include ForeverMaker")
}

func assetURL(assets []asset, name string) string {
	for _, item := range assets {
		if item.Name == name {
			return item.BrowserDownloadURL
		}
	}

	return ""
}

func checksum(sums, name string) (string, bool) {
	for _, line := range strings.Split(sums, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[0]) != sha256.Size*2 {
			continue
		}

		file := strings.TrimPrefix(fields[1], "*")
		if file == name {
			return fields[0], true
		}
	}

	return "", false
}

const (
	older = -1
	same  = 0
	newer = 1
)

func compare(current, latest string) int {
	have, ok := parseVersion(current)
	if !ok {
		return older
	}

	want, ok := parseVersion(latest)
	if !ok {
		return newer
	}

	for i := 0; i < 3; i++ {
		if have[i] > want[i] {
			return newer
		}

		if have[i] < want[i] {
			return older
		}
	}

	return same
}

func parseVersion(value string) ([3]int, bool) {
	var parsed [3]int
	parts := strings.Split(strings.TrimPrefix(value, "v"), ".")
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

func programPath() (string, error) {
	if ProgramPath != "" {
		return ProgramPath, nil
	}

	path, err := os.Executable()
	if err != nil {
		return "", err
	}

	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return path, nil
	}

	return resolved, nil
}

func fetch(ctx context.Context, client *http.Client, url string, api bool) ([]byte, int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}

	request.Header.Set("User-Agent", "forevermaker")
	if api {
		request.Header.Set("Accept", "application/vnd.github+json")
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("the latest release could not be read")
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 100<<20))
	if err != nil {
		return nil, response.StatusCode, fmt.Errorf("the latest release could not be read")
	}

	return body, response.StatusCode, nil
}

func install(path string, payload []byte) error {
	partial := path + ".download"
	if err := os.Remove(partial); err != nil && !os.IsNotExist(err) {
		return err
	}

	file, err := os.OpenFile(partial, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}

	_, writeErr := file.Write(payload)
	closeErr := file.Close()
	if writeErr != nil {
		os.Remove(partial)
		return writeErr
	}

	if closeErr != nil {
		os.Remove(partial)
		return closeErr
	}

	if runtime.GOOS == "windows" {
		previous := path + ".old"
		_ = os.Remove(previous)
		if err := os.Rename(path, previous); err != nil {
			os.Remove(partial)
			return err
		}

		if err := os.Rename(partial, path); err != nil {
			_ = os.Rename(previous, path)
			os.Remove(partial)
			return err
		}

		return nil
	}

	if err := os.Rename(partial, path); err != nil {
		os.Remove(partial)
		return err
	}

	return nil
}
