package upload

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"forevermaker.local/companion/internal/auth"
)

// InboxQuest is one unfinished quest to place in the addon for one character.
type InboxQuest struct {
	Game    string `json:"game"`
	Import  string `json:"import"`
	Name    string `json:"name"`
	Realm   string `json:"realm,omitempty"`
	Surname string `json:"surname,omitempty"`
}

// AddonDirs finds ForeverMaker addon folders under a World of Warcraft directory.
// Symlinks to the same folder are returned once.
func AddonDirs(root string) ([]string, error) {
	candidates := []string{filepath.Join(root, "Interface", "AddOns", "ForeverMaker")}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("the World of Warcraft folder could not be read")
	}

	for _, entry := range entries {
		if entry.IsDir() {
			candidates = append(candidates, filepath.Join(root, entry.Name(), "Interface", "AddOns", "ForeverMaker"))
		}
	}

	seen := map[string]bool{}
	var dirs []string
	for _, candidate := range candidates {
		info, err := os.Stat(filepath.Join(candidate, "ForeverMaker.toc"))
		if err != nil || info.IsDir() {
			continue
		}

		resolved, err := filepath.EvalSymlinks(candidate)
		if err != nil {
			resolved = candidate
		}

		if seen[resolved] {
			continue
		}

		seen[resolved] = true
		dirs = append(dirs, resolved)
	}

	return dirs, nil
}

// WriteInbox replaces InboxData.lua in each addon folder.
// It reports whether a file was written.
func WriteInbox(dirs []string, quests []InboxQuest) (bool, error) {
	body := inboxSource(quests)
	wrote := false
	for _, dir := range dirs {
		path := filepath.Join(dir, "InboxData.lua")
		current, err := os.ReadFile(path)
		if err == nil && string(current) == body {
			continue
		}

		if err != nil && !os.IsNotExist(err) {
			return false, fmt.Errorf("the addon inbox could not be written")
		}

		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return false, fmt.Errorf("the addon inbox could not be written")
		}

		wrote = true
	}

	return wrote, nil
}

func inboxSource(quests []InboxQuest) string {
	var body strings.Builder
	body.WriteString("-- Written by forevermaker download. A reload reads this file into the addon.\n")
	body.WriteString("ForeverMakerInbox = {\n")
	for _, quest := range quests {
		if quest.Game != "classic" && quest.Game != "forever" || strings.TrimSpace(quest.Import) == "" || quest.Name == "" {
			continue
		}

		if quest.Game == "classic" && quest.Realm == "" || quest.Game == "forever" && quest.Surname == "" {
			continue
		}

		if quest.Game == "forever" {
			fmt.Fprintf(&body, "\t{ game = %q, name = %q, surname = %q, text = %s },\n", quest.Game, quest.Name, quest.Surname, luaLong(quest.Import))
			continue
		}

		fmt.Fprintf(&body, "\t{ game = %q, name = %q, realm = %q, text = %s },\n", quest.Game, quest.Name, quest.Realm, luaLong(quest.Import))
	}

	body.WriteString("}\n")
	return body.String()
}

func luaLong(text string) string {
	equals := ""
	for {
		if !strings.Contains(text, "]"+equals+"]") {
			return "[" + equals + "[" + text + "]" + equals + "]"
		}

		equals += "="
	}
}

// Download writes the signed-in account's accepted quests into the addon inbox.
func Download(ctx context.Context, origin, dir, root string, stdout io.Writer) error {
	return syncAccepted(ctx, origin, dir, root, stdout, true)
}

func syncAccepted(ctx context.Context, origin, dir, root string, stdout io.Writer, announce bool) error {
	quests, err := acceptedQuests(ctx, origin, dir)
	if err != nil {
		return err
	}

	dirs, err := AddonDirs(root)
	if err != nil {
		return err
	}

	if len(dirs) == 0 {
		return fmt.Errorf("the ForeverMaker addon was not found")
	}

	wrote, err := WriteInbox(dirs, quests)
	if err != nil {
		return err
	}

	if !announce && !wrote {
		return nil
	}

	count := 0
	for _, quest := range quests {
		if (quest.Game == "classic" && quest.Realm != "" || quest.Game == "forever" && quest.Surname != "") && quest.Name != "" && strings.TrimSpace(quest.Import) != "" {
			count++
		}
	}

	if count == 0 {
		fmt.Fprintln(stdout, "No quests are accepted.")
		return nil
	}

	if count == 1 {
		fmt.Fprintln(stdout, "Wrote 1 quest. A /reload loads it.")
		return nil
	}

	fmt.Fprintf(stdout, "Wrote %d quests. A /reload loads them.\n", count)
	return nil
}

func acceptedQuests(ctx context.Context, origin, dir string) ([]InboxQuest, error) {
	site, err := auth.ParseOrigin(origin)
	if err != nil {
		return nil, err
	}

	session, err := auth.Load(dir)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, site+"/api/quests/accepted", nil)
	if err != nil {
		return nil, err
	}

	request.Header.Set("Authorization", "Bearer "+session.Token)
	request.Header.Set("Accept", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("the site could not be reached")
	}

	defer response.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("the site could not send the quests")
	}

	if response.StatusCode == http.StatusUnauthorized {
		return nil, auth.ErrNotSignedIn
	}

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the site could not send the quests")
	}

	var parsed struct {
		Quests []InboxQuest `json:"quests"`
	}
	if json.Unmarshal(payload, &parsed) != nil || parsed.Quests == nil {
		return nil, fmt.Errorf("the site could not send the quests")
	}

	return parsed.Quests, nil
}
