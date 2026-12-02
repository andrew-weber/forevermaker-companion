package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyReplacesAnOlderProgram(t *testing.T) {
	payload := []byte("newer-program")
	dir := t.TempDir()
	program := filepath.Join(dir, "forevermaker")
	if err := os.WriteFile(program, []byte("older-program"), 0o755); err != nil {
		t.Fatal(err)
	}

	restore := serve(t, "v0.1.1", "linux", "amd64", payload)
	t.Cleanup(restore)
	ProgramPath = program
	t.Cleanup(func() { ProgramPath = "" })

	var output bytes.Buffer
	if err := Apply(context.Background(), "v0.1.0", "linux", "amd64", &output); err != nil {
		t.Fatal(err)
	}

	if output.String() != "Updated this program to v0.1.1.\n" {
		t.Fatalf("output: %q", output.String())
	}

	got, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(payload) {
		t.Fatalf("program: %q", got)
	}

	if _, err := os.Stat(program + ".download"); !os.IsNotExist(err) {
		t.Fatal("download file was left behind")
	}
}

func TestApplyLeavesTheCurrentProgram(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "forevermaker")
	if err := os.WriteFile(program, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}

	restore := serve(t, "v0.1.0", "linux", "amd64", []byte("other"))
	t.Cleanup(restore)
	ProgramPath = program
	t.Cleanup(func() { ProgramPath = "" })

	var output bytes.Buffer
	if err := Apply(context.Background(), "v0.1.0", "linux", "amd64", &output); err != nil {
		t.Fatal(err)
	}

	if output.String() != "You are up to date.\n" {
		t.Fatalf("output: %q", output.String())
	}

	got, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "current" {
		t.Fatalf("program: %q", got)
	}
}

func TestApplyRefusesANewerLocalBuild(t *testing.T) {
	restore := serve(t, "v0.1.0", "linux", "amd64", []byte("older"))
	t.Cleanup(restore)

	var output bytes.Buffer
	if err := Apply(context.Background(), "v0.2.0", "linux", "amd64", &output); err != nil {
		t.Fatal(err)
	}

	if output.String() != "This build is newer than the latest release, v0.1.0.\n" {
		t.Fatalf("output: %q", output.String())
	}
}

func TestApplyUpdatesADevBuild(t *testing.T) {
	payload := []byte("released")
	dir := t.TempDir()
	program := filepath.Join(dir, "forevermaker")
	if err := os.WriteFile(program, []byte("dev"), 0o755); err != nil {
		t.Fatal(err)
	}

	restore := serve(t, "v0.1.0", "windows", "amd64", payload)
	t.Cleanup(restore)
	ProgramPath = program
	t.Cleanup(func() { ProgramPath = "" })

	var output bytes.Buffer
	if err := Apply(context.Background(), "dev", "windows", "amd64", &output); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(payload) {
		t.Fatalf("program: %q", got)
	}
}

func TestApplyRefusesABadChecksum(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "forevermaker")
	if err := os.WriteFile(program, []byte("keep"), 0o755); err != nil {
		t.Fatal(err)
	}

	name := assetName("linux", "arm64")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(release{
				TagName: "v0.1.1",
				Assets: []asset{
					{Name: name, BrowserDownloadURL: "http://" + r.Host + "/file"},
					{Name: "SHA256SUMS", BrowserDownloadURL: "http://" + r.Host + "/sums"},
				},
			})
		case "/file":
			_, _ = w.Write([]byte("tampered"))
		case "/sums":
			_, _ = w.Write([]byte(strings.Repeat("ab", 32) + "  " + name + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	previous := ReleaseURL
	ReleaseURL = server.URL + "/latest"
	ProgramPath = program
	t.Cleanup(func() {
		ReleaseURL = previous
		ProgramPath = ""
	})

	err := Apply(context.Background(), "v0.1.0", "linux", "arm64", ioDiscard())
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("error: %v", err)
	}

	got, readErr := os.ReadFile(program)
	if readErr != nil {
		t.Fatal(readErr)
	}

	if string(got) != "keep" {
		t.Fatalf("program: %q", got)
	}
}

func TestApplyDesktopReplacesTheWindow(t *testing.T) {
	payload := []byte("newer-window")
	dir := t.TempDir()
	program := filepath.Join(dir, "forevermaker-desktop")
	if err := os.WriteFile(program, []byte("older-window"), 0o755); err != nil {
		t.Fatal(err)
	}

	restore := serveDesktop(t, "v0.1.3", "linux", "amd64", payload)
	t.Cleanup(restore)
	ProgramPath = program
	t.Cleanup(func() { ProgramPath = "" })

	latest, newer, err := Available(context.Background(), "v0.1.2", "linux", "amd64", true)
	if err != nil || !newer || latest != "v0.1.3" {
		t.Fatalf("available: %s newer=%v err=%v", latest, newer, err)
	}

	var output bytes.Buffer
	if err := ApplyDesktop(context.Background(), "v0.1.2", "linux", "amd64", &output); err != nil {
		t.Fatal(err)
	}

	if output.String() != "Updated ForeverMaker to v0.1.3.\n" {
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

func TestApplyDesktopInstallsTheMacApp(t *testing.T) {
	binary := []byte("mac-window")
	var packed bytes.Buffer
	writer := zip.NewWriter(&packed)
	file, err := writer.Create("ForeverMaker.app/Contents/MacOS/forevermaker-desktop")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := file.Write(binary); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	program := filepath.Join(dir, "forevermaker-desktop")
	if err := os.WriteFile(program, []byte("old-mac"), 0o755); err != nil {
		t.Fatal(err)
	}

	restore := serveDesktop(t, "v0.1.3", "darwin", "arm64", packed.Bytes())
	t.Cleanup(restore)
	ProgramPath = program
	t.Cleanup(func() { ProgramPath = "" })

	if err := ApplyDesktop(context.Background(), "dev", "darwin", "arm64", ioDiscard()); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(binary) {
		t.Fatalf("program: %q", got)
	}
}

func TestCompareVersions(t *testing.T) {
	if compare("v0.1.0", "v0.1.0") != same {
		t.Fatal("equal")
	}

	if compare("v0.1.0", "v0.1.1") != older {
		t.Fatal("older patch")
	}

	if compare("v0.10.0", "v0.9.0") != newer {
		t.Fatal("numeric minor")
	}

	if compare("dev", "v0.1.0") != older {
		t.Fatal("dev")
	}
}

func serve(t *testing.T, tag, goos, goarch string, payload []byte) func() {
	t.Helper()
	name := assetName(goos, goarch)
	sum := sha256.Sum256(payload)
	line := hex.EncodeToString(sum[:]) + "  " + name + "\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			if r.Header.Get("User-Agent") != "forevermaker" {
				http.Error(w, "agent", http.StatusBadRequest)
				return
			}

			_ = json.NewEncoder(w).Encode(release{
				TagName: tag,
				Assets: []asset{
					{Name: name, BrowserDownloadURL: serverURL(r, "/file")},
					{Name: "SHA256SUMS", BrowserDownloadURL: serverURL(r, "/sums")},
				},
			})
		case "/file":
			_, _ = w.Write(payload)
		case "/sums":
			_, _ = w.Write([]byte(line))
		default:
			http.NotFound(w, r)
		}
	}))

	previous := ReleaseURL
	ReleaseURL = server.URL + "/latest"

	return func() {
		server.Close()
		ReleaseURL = previous
	}
}

func serveDesktop(t *testing.T, tag, goos, goarch string, payload []byte) func() {
	t.Helper()
	name := releaseAsset(true, goos, goarch)
	sum := sha256.Sum256(payload)
	line := hex.EncodeToString(sum[:]) + "  " + name + "\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(release{
				TagName: tag,
				Assets: []asset{
					{Name: name, BrowserDownloadURL: serverURL(r, "/file")},
					{Name: "SHA256SUMS", BrowserDownloadURL: serverURL(r, "/sums")},
				},
			})
		case "/file":
			_, _ = w.Write(payload)
		case "/sums":
			_, _ = w.Write([]byte(line))
		default:
			http.NotFound(w, r)
		}
	}))

	previous := ReleaseURL
	ReleaseURL = server.URL + "/latest"

	return func() {
		server.Close()
		ReleaseURL = previous
	}
}

func serverURL(r *http.Request, path string) string {
	return "http://" + r.Host + path
}

func ioDiscard() *bytes.Buffer {
	return &bytes.Buffer{}
}
