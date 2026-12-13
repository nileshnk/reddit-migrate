//go:build integration

package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/nileshnk/reddit-migrate/internal/testutil"
	"github.com/nileshnk/reddit-migrate/internal/types"
)

// Live tests use cookie auth only. OAuth live coverage will be added later.

func requireEnv(t *testing.T, key string) string {
	t.Helper()
	v := os.Getenv(key)
	if v == "" {
		t.Skipf("skipping integration test: %s not set", key)
	}
	return v
}

func liveAPIURL() string {
	if u := os.Getenv("LIVE_API_URL"); u != "" {
		return u
	}
	return "http://127.0.0.1:5005"
}

func postJSON(t *testing.T, path string, payload interface{}) *http.Response {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp, err := http.Post(liveAPIURL()+path, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return resp
}

func TestLiveHealthCheck(t *testing.T) {
	testutil.InitTestLoggersFromEnv()
	resp, err := http.Get(liveAPIURL() + "/api/health")
	if err != nil {
		t.Skipf("live API not reachable at %s: %v", liveAPIURL(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestLiveVerifySourceCookie(t *testing.T) {
	cookie := requireEnv(t, "SOURCE_REDDIT_COOKIE")
	testutil.InitTestLoggersFromEnv()
	testutil.ResetHTTPClient()

	resp := postJSON(t, "/api/verify-cookie", map[string]string{"cookie": cookie})
	defer resp.Body.Close()

	var body types.TokenResponseType
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Success {
		t.Fatalf("source cookie verification failed: %+v", body)
	}
	if body.Data.Username == "" {
		t.Fatal("expected username in verify-cookie response")
	}
}

func TestLiveVerifyDestCookie(t *testing.T) {
	cookie := requireEnv(t, "DEST_REDDIT_COOKIE")
	testutil.InitTestLoggersFromEnv()
	testutil.ResetHTTPClient()

	resp := postJSON(t, "/api/verify-cookie", map[string]string{"cookie": cookie})
	defer resp.Body.Close()

	var body types.TokenResponseType
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Success {
		t.Fatalf("dest cookie verification failed: %+v", body)
	}
}

func TestLiveAccountCountsWithCookie(t *testing.T) {
	cookie := requireEnv(t, "SOURCE_REDDIT_COOKIE")
	testutil.InitTestLoggersFromEnv()
	testutil.ResetHTTPClient()

	resp := postJSON(t, "/api/account-counts", map[string]string{
		"auth_method": "cookie",
		"cookie":      cookie,
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("account-counts status %d", resp.StatusCode)
	}
}

func TestLiveSubredditsWithCookie(t *testing.T) {
	cookie := requireEnv(t, "SOURCE_REDDIT_COOKIE")
	testutil.InitTestLoggersFromEnv()
	testutil.ResetHTTPClient()

	resp := postJSON(t, "/api/subreddits", map[string]string{
		"auth_method": "cookie",
		"cookie":      cookie,
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("subreddits status %d", resp.StatusCode)
	}
}
