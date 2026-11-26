package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// The token endpoint as Saxo runs it: 201 Created with the tokens
func tokenServer(t *testing.T, status int, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	old := authURL
	authURL = srv.URL
	t.Cleanup(func() { authURL = old })
}

func testAuth(t *testing.T) *Auth {
	return &Auth{AppKey: "key", RedirectURI: "https://example.org/saxo", StateDir: t.TempDir(),
		secret: func() string { return "secret" }}
}

func TestTokenRequestAccepts201(t *testing.T) {
	tokenServer(t, http.StatusCreated,
		`{"access_token":"at-secret","refresh_token":"rt-secret","expires_in":1200,"refresh_token_expires_in":3600}`)
	a := testAuth(t)
	tok, err := a.tokenRequest(context.Background(), url.Values{"grant_type": {"refresh_token"}})
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "at-secret" || tok.RefreshToken != "rt-secret" {
		t.Fatalf("got %+v", tok)
	}
	saved, err := a.ReadToken()
	if err != nil || saved.RefreshToken != "rt-secret" {
		t.Fatalf("saved %+v, %v", saved, err)
	}
}

func TestTokenRequestErrorsLeaveTokensOut(t *testing.T) {
	for _, status := range []int{http.StatusMultipleChoices, http.StatusBadGateway} {
		tokenServer(t, status, `{"access_token":"at-secret","refresh_token":"rt-secret"}`)
		_, err := testAuth(t).tokenRequest(context.Background(), url.Values{})
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatalf("%d: %v", status, err)
		}
	}
}

func TestTokenRequest4xxIsLoginRequired(t *testing.T) {
	tokenServer(t, http.StatusBadRequest, `{"error":"invalid_grant"}`)
	_, err := testAuth(t).tokenRequest(context.Background(), url.Values{})
	if err == nil || !strings.Contains(err.Error(), "invalid_grant") || !strings.Contains(err.Error(), errLoginRequired.Error()) {
		t.Fatalf("got %v", err)
	}
}

func TestReadLine(t *testing.T) {
	for in, want := range map[string]string{"https://example.org/saxo?code=c&state=s\n": "https://example.org/saxo?code=c&state=s",
		"  https://x/y \r\nmore\n": "https://x/y", "https://x/z": "https://x/z"} {
		if got, err := readLine(strings.NewReader(in)); err != nil || got != want {
			t.Errorf("%q: %q, %v", in, got, err)
		}
	}
	if _, err := readLine(strings.NewReader("\n")); err == nil {
		t.Error("an empty line passed")
	}
}
