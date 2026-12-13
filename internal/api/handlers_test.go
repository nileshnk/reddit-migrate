package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nileshnk/reddit-migrate/internal/apptest"
	"github.com/nileshnk/reddit-migrate/internal/testutil"
	"github.com/nileshnk/reddit-migrate/internal/types"
)

func TestHealthCheck(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	resp, err := http.Get(apiSrv.URL + "/api/health")
	if err != nil {
		t.Fatalf("health request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "healthy" {
		t.Fatalf("status field = %q", body["status"])
	}
}

func TestVerifyCookie(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	payload, _ := json.Marshal(map[string]string{"cookie": testutil.SourceCookie()})
	resp, err := http.Post(apiSrv.URL+"/api/verify-cookie", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("verify-cookie: %v", err)
	}
	defer resp.Body.Close()

	var body types.TokenResponseType
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.Success || body.Data.Username != testutil.TestSourceUser {
		t.Fatalf("unexpected response: %+v", body)
	}
}

func TestSubredditsHandler(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	payload, _ := json.Marshal(map[string]string{
		"auth_method": "cookie",
		"cookie":      testutil.SourceCookie(),
	})
	resp, err := http.Post(apiSrv.URL+"/api/subreddits", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("subreddits: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestSavedPostsHandler(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	payload, _ := json.Marshal(map[string]string{
		"auth_method": "cookie",
		"cookie":      testutil.SourceCookie(),
		"username":    testutil.TestSourceUser,
	})
	resp, err := http.Post(apiSrv.URL+"/api/saved-posts", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("saved-posts: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestSavedCommentsHandler(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	payload, _ := json.Marshal(map[string]string{
		"auth_method": "cookie",
		"cookie":      testutil.SourceCookie(),
		"username":    testutil.TestSourceUser,
	})
	resp, err := http.Post(apiSrv.URL+"/api/saved-comments", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("saved-comments: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestMultiredditsHandler(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	payload, _ := json.Marshal(map[string]string{
		"auth_method": "cookie",
		"cookie":      testutil.SourceCookie(),
	})
	resp, err := http.Post(apiSrv.URL+"/api/multireddits", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("multireddits: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestAccountCountsHandler(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	payload, _ := json.Marshal(map[string]string{
		"auth_method": "cookie",
		"cookie":      testutil.SourceCookie(),
		"username":    testutil.TestSourceUser,
	})
	resp, err := http.Post(apiSrv.URL+"/api/account-counts", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("account-counts: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestExportHandler(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	payload, _ := json.Marshal(map[string]string{
		"auth_method": "cookie",
		"cookie":      testutil.SourceCookie(),
		"username":    testutil.TestSourceUser,
	})
	resp, err := http.Post(apiSrv.URL+"/api/export", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestMigrateSubredditsOnly(t *testing.T) {
	fr, apiSrv := apptest.SetupMockedReddit(t)

	req := types.MigrationRequestType{
		AuthMethod:          "cookie",
		SourceAccountCookie: testutil.SourceCookie(),
		DestAccountCookie:   testutil.DestCookie(),
		Preferences: types.PreferencesType{
			MigrateSubredditBool: true,
		},
	}
	payload, _ := json.Marshal(req)
	resp, err := http.Post(apiSrv.URL+"/api/migrate", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	defer resp.Body.Close()

	var body types.MigrationResponseType
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(fr.SubscribeCalls) == 0 {
		t.Fatal("expected subscribe calls on fake Reddit")
	}
}

func TestMigrateCustomHandler(t *testing.T) {
	_, apiSrv := apptest.SetupMockedReddit(t)

	payload, _ := json.Marshal(map[string]interface{}{
		"auth_method":           "cookie",
		"source_account_cookie": testutil.SourceCookie(),
		"dest_account_cookie":   testutil.DestCookie(),
		"selected_subreddits":   []string{"sourceSub1"},
		"selected_posts":        []string{"t3_post1"},
		"delete_source_subreddits": false,
		"delete_source_posts":      false,
	})
	resp, err := http.Post(apiSrv.URL+"/api/migrate-custom", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("migrate-custom: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

