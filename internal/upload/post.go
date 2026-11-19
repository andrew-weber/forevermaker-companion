package upload

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"forevermaker.local/companion/internal/auth"
)

const completionsPath = "/api/quests/completions"

type result struct {
	Stored  []json.RawMessage `json:"stored"`
	Skipped []json.RawMessage `json:"skipped"`
}

// Send posts each character file with the saved session.
func Send(ctx context.Context, origin, dir string, saves []Save, stdout io.Writer) error {
	return deliver(ctx, origin, dir, saves, stdout, true)
}

func deliver(ctx context.Context, origin, dir string, saves []Save, stdout io.Writer, announce bool) error {
	site, err := auth.ParseOrigin(origin)
	if err != nil {
		return err
	}

	session, err := auth.Load(dir)
	if err != nil {
		return err
	}

	if !session.ExpiresAt.IsZero() && !session.ExpiresAt.After(time.Now()) {
		return auth.ErrNotSignedIn
	}

	if len(saves) == 0 {
		if announce {
			fmt.Fprintln(stdout, "No character files were found.")
		}

		return nil
	}

	client := &http.Client{Timeout: 15 * time.Second}
	sent := 0

	for _, save := range saves {
		if unchanged(dir, site, session.Token, save.Path, save.Text) {
			continue
		}

		stored, skipped, err := post(ctx, client, site, session.Token, save.Text)
		if err != nil {
			return err
		}

		sent++
		fmt.Fprintf(stdout, "%s/%s: stored %d, left out %d.\n", save.Realm, save.Character, stored, skipped)

		if err := remember(dir, site, session.Token, save.Path, save.Text); err != nil {
			return err
		}
	}

	if sent == 0 && announce {
		fmt.Fprintln(stdout, "No character files have changed.")
	}

	return nil
}

func post(ctx context.Context, client *http.Client, site, token, text string) (int, int, error) {
	body, err := json.Marshal(map[string]string{"savedVariables": text})
	if err != nil {
		return 0, 0, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, site+completionsPath, bytes.NewReader(body))
	if err != nil {
		return 0, 0, err
	}

	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return 0, 0, fmt.Errorf("the site could not be reached")
	}

	defer response.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(response.Body, 65536))
	if err != nil {
		return 0, 0, fmt.Errorf("the site could not accept the file")
	}

	if response.StatusCode == http.StatusUnauthorized {
		return 0, 0, auth.ErrNotSignedIn
	}

	if response.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("the site could not accept the file")
	}

	var parsed result
	if json.Unmarshal(payload, &parsed) != nil {
		return 0, 0, fmt.Errorf("the site could not accept the file")
	}

	return len(parsed.Stored), len(parsed.Skipped), nil
}
