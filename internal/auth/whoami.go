package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const mePath = "/api/me"

var displayNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _-]{1,30}[A-Za-z0-9]$`)

// Current asks the website who the saved session belongs to.
// The name is empty when the site accepts the session and sends no usable display name.
func Current(ctx context.Context, origin, dir string) (string, error) {
	site, err := ParseOrigin(origin)
	if err != nil {
		return "", err
	}

	session, err := Load(dir)
	if err != nil {
		return "", err
	}

	if !session.ExpiresAt.IsZero() && !session.ExpiresAt.After(time.Now()) {
		return "", ErrNotSignedIn
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, site+mePath, nil)
	if err != nil {
		return "", err
	}

	request.Header.Set("Authorization", "Bearer "+session.Token)
	request.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}

	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("the site could not be reached")
	}

	defer response.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(response.Body, 8192))
	if err != nil {
		return "", fmt.Errorf("the site could not confirm the session")
	}

	if response.StatusCode == http.StatusUnauthorized {
		return "", ErrNotSignedIn
	}

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the site could not confirm the session")
	}

	var body struct {
		DisplayName string `json:"displayName"`
	}

	_ = json.Unmarshal(payload, &body)

	if displayNamePattern.MatchString(body.DisplayName) {
		return body.DisplayName, nil
	}

	return "", nil
}

// Whoami asks the website who the saved session belongs to.
func Whoami(ctx context.Context, origin, dir string, stdout io.Writer) error {
	name, err := Current(ctx, origin, dir)
	if err != nil {
		return err
	}

	if name != "" {
		fmt.Fprintf(stdout, "You are authenticated as %s.\n", name)
		return nil
	}

	fmt.Fprintln(stdout, "You are authenticated.")

	return nil
}
