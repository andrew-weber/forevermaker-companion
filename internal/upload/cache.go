package upload

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type uploadCache struct {
	Entries []cachedUpload `json:"entries"`
}

type cachedUpload struct {
	Site    string `json:"site"`
	Session string `json:"session"`
	Path    string `json:"path"`
	Sum     string `json:"sum"`
}

func cachePath(dir string) string {
	return filepath.Join(dir, "uploads.json")
}

func unchanged(dir, site, token, path, text string) bool {
	cache, err := readCache(dir)
	if err != nil {
		return false
	}

	want := cachedUpload{
		Site:    site,
		Session: fingerprint(token),
		Path:    filepath.Clean(path),
		Sum:     fingerprint(text),
	}

	for _, entry := range cache.Entries {
		if entry == want {
			return true
		}
	}

	return false
}

func remember(dir, site, token, path, text string) error {
	cache, err := readCache(dir)
	if err != nil {
		cache = uploadCache{}
	}

	entry := cachedUpload{
		Site:    site,
		Session: fingerprint(token),
		Path:    filepath.Clean(path),
		Sum:     fingerprint(text),
	}
	replaced := false

	for i, saved := range cache.Entries {
		if saved.Site == entry.Site && saved.Session == entry.Session && saved.Path == entry.Path {
			cache.Entries[i] = entry
			replaced = true
			break
		}
	}

	if !replaced {
		cache.Entries = append(cache.Entries, entry)
	}

	return writeCache(dir, cache)
}

func readCache(dir string) (uploadCache, error) {
	body, err := os.ReadFile(cachePath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return uploadCache{}, nil
	}

	if err != nil {
		return uploadCache{}, err
	}

	var cache uploadCache
	if json.Unmarshal(body, &cache) != nil {
		return uploadCache{}, nil
	}

	return cache, nil
}

func writeCache(dir string, cache uploadCache) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	body, err := json.Marshal(cache)
	if err != nil {
		return err
	}

	path := cachePath(dir)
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

func fingerprint(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
