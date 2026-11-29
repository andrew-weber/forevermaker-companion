package auth

import (
	"testing"
)

func TestParseOrigin(t *testing.T) {
	allowed := []string{
		"http://localhost:3000",
		"http://127.0.0.1:3000/",
		"https://forevermaker.xyz",
	}

	for _, raw := range allowed {
		got, err := ParseOrigin(raw)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}

		if got == "" || got[len(got)-1] == '/' {
			t.Fatalf("origin %q", got)
		}
	}

	for _, raw := range []string{"http://evil.example", "https://user:pass@forevermaker.xyz", "ftp://localhost", ""} {
		if _, err := ParseOrigin(raw); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func TestResolveOrigin(t *testing.T) {
	t.Setenv("FOREVERMAKER_ORIGIN", "")
	if ResolveOrigin("") != PublicOrigin {
		t.Fatal(ResolveOrigin(""))
	}

	if ResolveOrigin("https://example.test") != "https://example.test" {
		t.Fatal(ResolveOrigin("https://example.test"))
	}

	t.Setenv("FOREVERMAKER_ORIGIN", "http://127.0.0.1:3000")
	if ResolveOrigin("https://example.test") != "http://127.0.0.1:3000" {
		t.Fatal(ResolveOrigin("https://example.test"))
	}
}
