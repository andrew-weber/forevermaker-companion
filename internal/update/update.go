package update

import (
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

// Apply downloads the latest release for this operating system and architecture
// and replaces the running program when the release is newer.
func Apply(ctx context.Context, current, goos, goarch string, stdout io.Writer) error {
	client := &http.Client{Timeout: 2 * time.Minute}
	body, status, err := fetch(ctx, client, ReleaseURL, true)
	if err != nil {
		return err
	}

	if status == http.StatusNotFound {
		return fmt.Errorf("no release is published")
	}

	if status != http.StatusOK {
		return fmt.Errorf("the latest release could not be read")
	}

	var published release
	if err := json.Unmarshal(body, &published); err != nil || published.TagName == "" {
		return fmt.Errorf("the latest release could not be read")
	}

	if _, ok := parseVersion(published.TagName); !ok {
		return fmt.Errorf("the latest release could not be read")
	}

	switch compare(current, published.TagName) {
	case newer:
		fmt.Fprintf(stdout, "This build is newer than the latest release, %s.\n", published.TagName)
		return nil
	case same:
		fmt.Fprintf(stdout, "You are up to date.\n")
		return nil
	}

	name := assetName(goos, goarch)
	fileURL := assetURL(published.Assets, name)
	sumsURL := assetURL(published.Assets, "SHA256SUMS")
	if fileURL == "" || sumsURL == "" {
		return fmt.Errorf("this computer's release file is not in %s", published.TagName)
	}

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

	path, err := programPath()
	if err != nil {
		return err
	}

	if err := install(path, payload); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Updated this program to %s.\n", published.TagName)

	return nil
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
	name := "forevermaker-" + goos + "-" + goarch
	if goos == "windows" {
		name += ".exe"
	}

	return name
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
