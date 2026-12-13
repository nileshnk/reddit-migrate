package api

import (
	"strings"
	"testing"

	"github.com/nileshnk/reddit-migrate/internal/testutil"
)

func TestExtractAuthDataCookieWithFakeReddit(t *testing.T) {
	testutil.NewFakeReddit(t).ConfigureHTTPClient()
	t.Cleanup(testutil.ResetHTTPClient)

	token, username, err := extractAuthData("cookie", testutil.SourceCookie(), "", "")
	if err != nil {
		t.Fatalf("extractAuthData: %v", err)
	}
	if token != testutil.TestSourceToken || username != testutil.TestSourceUser {
		t.Fatalf("token=%q username=%q", token, username)
	}
}

func TestExtractAuthDataMissingToken(t *testing.T) {
	_, _, err := extractAuthData("cookie", "reddit_session=abc", "", "")
	if err == nil {
		t.Fatal("expected error for cookie without token_v2")
	}
	if !strings.Contains(err.Error(), "token") && !strings.Contains(err.Error(), "parse") && !strings.Contains(err.Error(), "cookie") {
		t.Fatalf("unexpected error: %v", err)
	}
}
