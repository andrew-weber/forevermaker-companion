package upload

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const maxSavedVariables = 65536

// Save is one character's ForeverMaker.lua.
type Save struct {
	Path      string
	Realm     string
	Character string
	Text      string
}

// CharacterFiles finds per-character ForeverMaker.lua files under a World of Warcraft folder.
// Each version folder's WTF directory is searched. The account-wide inbox is not included.
func CharacterFiles(root string) ([]Save, error) {
	roots, err := wtfRoots(root)
	if err != nil {
		return nil, err
	}

	var saves []Save

	for _, wtf := range roots {
		err = filepath.WalkDir(wtf, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return fmt.Errorf("the World of Warcraft folder could not be read")
			}

			if entry.IsDir() || !isCharacterSave(path) {
				return nil
			}

			save, err := readSave(path)
			if err != nil {
				return err
			}

			saves = append(saves, save)

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return saves, nil
}

// OneFile reads a single character file the player named.
func OneFile(path string) (Save, error) {
	if !isCharacterSave(path) {
		return Save{}, fmt.Errorf("choose a character ForeverMaker.lua file")
	}

	return readSave(path)
}

func isCharacterSave(path string) bool {
	parts := strings.Split(filepath.ToSlash(filepath.Clean(path)), "/")
	count := len(parts)

	return count >= 6 &&
		parts[count-1] == "ForeverMaker.lua" &&
		parts[count-2] == "SavedVariables" &&
		parts[count-6] == "Account"
}

func readSave(path string) (Save, error) {
	parts := strings.Split(filepath.ToSlash(filepath.Clean(path)), "/")
	count := len(parts)
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return Save{}, fmt.Errorf("a character file could not be read")
	}

	label := parts[count-4] + "/" + parts[count-3]
	if info.Size() < 1 {
		return Save{}, fmt.Errorf("%s is empty", label)
	}

	if info.Size() > maxSavedVariables {
		return Save{}, fmt.Errorf("%s is too large to upload", label)
	}

	body, err := os.ReadFile(path)
	if err != nil {
		return Save{}, fmt.Errorf("a character file could not be read")
	}

	return Save{
		Path:      path,
		Realm:     parts[count-4],
		Character: parts[count-3],
		Text:      string(body),
	}, nil
}
