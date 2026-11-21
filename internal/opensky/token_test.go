package opensky

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTokenManagerFetchesAndCachesToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"abc123","expires_in":1800}`))
	}))
	defer srv.Close()

	tm := NewTokenManager("id", "secret", srv.URL)
	tok, err := tm.Token(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tok != "abc123" {
		t.Fatalf("expected abc123, got %s", tok)
	}
	// second call should not hit server again; verify by closing? Instead check expiry cached.
	if tm.ExpiresAt().IsZero() {
		t.Fatal("expected expiresAt set")
	}
	// second call should use cache, not hit server
	hits := 0
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"second","expires_in":1800}`))
	}))
	defer srv2.Close()
	tm2 := NewTokenManager("id", "secret", srv2.URL)
	_, _ = tm2.Token(context.Background())
	_, _ = tm2.Token(context.Background())
	if hits != 1 {
		t.Fatalf("expected 1 server hit, got %d", hits)
	}
}

func TestTokenManagerAnonymousReturnsEmpty(t *testing.T) {
	tm := NewTokenManager("", "", "")
	tok, err := tm.Token(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tok != "" {
		t.Fatalf("expected empty token for anonymous, got %s", tok)
	}
}