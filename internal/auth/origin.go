package auth

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// PublicOrigin is the website a player reaches with no saved address and no override.
const PublicOrigin = "https://forevermaker.xyz"

// ResolveOrigin picks the website for this run.
// FOREVERMAKER_ORIGIN wins, then a saved address, then PublicOrigin.
func ResolveOrigin(saved string) string {
	if env := os.Getenv("FOREVERMAKER_ORIGIN"); env != "" {
		return env
	}

	if saved != "" {
		return saved
	}

	return PublicOrigin
}

// ParseOrigin accepts the public website. HTTPS is allowed for any host.
// Plain HTTP is allowed only for localhost, so a verifier is not sent to an arbitrary site.
func ParseOrigin(raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("origin must be a website address")
	}

	if parsed.Path != "" && parsed.Path != "/" {
		return "", fmt.Errorf("origin must be a website address")
	}

	switch parsed.Scheme {
	case "https":
	case "http":
		if parsed.Hostname() != "localhost" && parsed.Hostname() != "127.0.0.1" {
			return "", fmt.Errorf("plain HTTP is only allowed for localhost")
		}
	default:
		return "", fmt.Errorf("origin must be https, or http on localhost")
	}

	return parsed.Scheme + "://" + parsed.Host, nil
}
