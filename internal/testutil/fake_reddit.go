package testutil

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/nileshnk/reddit-migrate/internal/config"
	"github.com/nileshnk/reddit-migrate/internal/httpclient"
)

const (
	TestSourceToken = "source-test-token"
	TestDestToken   = "dest-test-token"
	TestSourceUser  = "source_user"
	TestDestUser    = "dest_user"
)

// FakeReddit is a test double for Reddit API endpoints.
type FakeReddit struct {
	Server           *httptest.Server
	SubscribeCalls   []string
	SaveCalls        []string
	UnsaveCalls      []string
	FriendPutCalls   []string
	FriendDeleteCalls []string
	MultiCreateCalls []string
	mu               sync.Mutex
}

// NewFakeReddit starts an httptest server mimicking Reddit OAuth and web endpoints.
func NewFakeReddit(t *testing.T) *FakeReddit {
	t.Helper()

	fr := &FakeReddit{}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/me.json", fr.handleMeJSON)
	mux.HandleFunc("/api/v1/me", fr.handleOAuthMe)
	mux.HandleFunc("/api/v1/access_token", fr.handleAccessToken)
	mux.HandleFunc("/subreddits/mine.json", fr.handleSubredditsMine)
	mux.HandleFunc("/user/", fr.handleUserSaved)
	mux.HandleFunc("/api/subscribe", fr.handleSubscribe)
	mux.HandleFunc("/api/save", fr.handleSave)
	mux.HandleFunc("/api/unsave", fr.handleUnsave)
	mux.HandleFunc("/api/multi/mine", fr.handleMultiMine)
	mux.HandleFunc("/api/multi/", fr.handleMultiCreate)
	mux.HandleFunc("/api/v1/me/friends/", fr.handleFriends)

	fr.Server = httptest.NewServer(mux)
	t.Cleanup(fr.Server.Close)
	return fr
}

// ConfigureHTTPClient points the app HTTP client at the fake Reddit server.
func (fr *FakeReddit) ConfigureHTTPClient() {
	base := strings.TrimRight(fr.Server.URL, "/")
	httpclient.Configure(base, base)
	httpclient.SetHTTP(fr.Server.Client())
}

// ResetHTTPClient restores default Reddit URLs and HTTP client.
func ResetHTTPClient() {
	httpclient.Configure("https://oauth.reddit.com", "https://www.reddit.com")
	httpclient.ResetHTTP()
}

func (fr *FakeReddit) tokenFromRequest(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	cookie := r.Header.Get("Cookie")
	if cookie == "" {
		return ""
	}
	for _, part := range strings.Split(cookie, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "token_v2=") {
			return strings.TrimPrefix(part, "token_v2=")
		}
	}
	return ""
}

func (fr *FakeReddit) usernameForToken(token string) string {
	switch token {
	case TestSourceToken:
		return TestSourceUser
	case TestDestToken:
		return TestDestUser
	default:
		return ""
	}
}

func (fr *FakeReddit) handleMeJSON(w http.ResponseWriter, r *http.Request) {
	token := fr.tokenFromRequest(r)
	user := fr.usernameForToken(token)
	if user == "" {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "Unauthorized"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]string{"name": user},
	})
}

func (fr *FakeReddit) handleOAuthMe(w http.ResponseWriter, r *http.Request) {
	token := fr.tokenFromRequest(r)
	user := fr.usernameForToken(token)
	if user == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"name": user,
		"data": map[string]string{"name": user},
	})
}

func (fr *FakeReddit) handleAccessToken(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"access_token": TestSourceToken,
		"token_type":   "bearer",
		"expires_in":   3600,
		"scope":        "identity read",
	})
}

func (fr *FakeReddit) handleSubredditsMine(w http.ResponseWriter, r *http.Request) {
	token := fr.tokenFromRequest(r)
	user := fr.usernameForToken(token)
	if user == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	subreddits := []map[string]interface{}{
		{"kind": "t5", "data": map[string]interface{}{"name": "t5_src1", "display_name": "sourceSub1", "subreddit_type": "public", "title": "Source Sub 1", "subscribers": 100}},
	}
	if user == TestDestUser {
		subreddits = []map[string]interface{}{
			{"kind": "t5", "data": map[string]interface{}{"name": "t5_dest1", "display_name": "destSub1", "subreddit_type": "public", "title": "Dest Sub 1", "subscribers": 50}},
		}
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"kind": "Listing",
		"data": map[string]interface{}{
			"after":    "",
			"children": subreddits,
		},
	})
}

func (fr *FakeReddit) handleUserSaved(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.URL.Path, "/saved.json") {
		http.NotFound(w, r)
		return
	}
	token := fr.tokenFromRequest(r)
	user := fr.usernameForToken(token)
	if user == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	posts := []map[string]interface{}{
		{"kind": "t3", "data": map[string]interface{}{"name": "t3_post1", "id": "post1", "title": "Test Post", "subreddit": "test", "author": "a", "permalink": "/r/test/comments/post1", "created_utc": 1000, "score": 1, "num_comments": 0}},
	}
	comments := []map[string]interface{}{
		{"kind": "t1", "data": map[string]interface{}{"name": "t1_comment1", "id": "comment1", "body": "Test comment", "subreddit": "test", "author": "a", "permalink": "/r/test/comments/x/comment1", "created_utc": 1000, "score": 1}},
	}

	children := append(posts, comments...)
	if user == TestDestUser {
		children = []map[string]interface{}{}
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"kind": "Listing",
		"data": map[string]interface{}{
			"after":    "",
			"children": children,
		},
	})
}

func (fr *FakeReddit) handleSubscribe(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	fr.mu.Lock()
	fr.SubscribeCalls = append(fr.SubscribeCalls, string(body))
	fr.mu.Unlock()
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{}"))
}

func (fr *FakeReddit) handleSave(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	fr.mu.Lock()
	fr.SaveCalls = append(fr.SaveCalls, string(body))
	fr.mu.Unlock()
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{}"))
}

func (fr *FakeReddit) handleUnsave(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	fr.mu.Lock()
	fr.UnsaveCalls = append(fr.UnsaveCalls, string(body))
	fr.mu.Unlock()
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("{}"))
}

func (fr *FakeReddit) handleMultiMine(w http.ResponseWriter, r *http.Request) {
	token := fr.tokenFromRequest(r)
	user := fr.usernameForToken(token)
	if user == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	multis := []map[string]interface{}{}
	if user == TestSourceUser {
		multis = append(multis, map[string]interface{}{
			"kind": "LabeledMulti",
			"data": map[string]interface{}{
				"name":          "my_multi",
				"display_name":  "My Multi",
				"path":          "/user/source_user/m/my_multi/",
				"description_md": "Test multi",
				"visibility":    "private",
				"created_utc":   1000.0,
				"num_subscribers": 2,
				"subreddits":    []map[string]string{{"name": "sourceSub1"}, {"name": "sourceSub2"}},
			},
		})
	}
	_ = json.NewEncoder(w).Encode(multis)
}

func (fr *FakeReddit) handleMultiCreate(w http.ResponseWriter, r *http.Request) {
	fr.mu.Lock()
	fr.MultiCreateCalls = append(fr.MultiCreateCalls, r.URL.Path)
	fr.mu.Unlock()
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte("{}"))
}

func (fr *FakeReddit) handleFriends(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimPrefix(r.URL.Path, "/api/v1/me/friends/")
	fr.mu.Lock()
	switch r.Method {
	case http.MethodPut:
		fr.FriendPutCalls = append(fr.FriendPutCalls, username)
	case http.MethodDelete:
		fr.FriendDeleteCalls = append(fr.FriendDeleteCalls, username)
	}
	fr.mu.Unlock()
	if r.Method == http.MethodDelete {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// SourceCookie returns a cookie string for the source test account.
func SourceCookie() string {
	return "reddit_session=src; token_v2=" + TestSourceToken
}

// DestCookie returns a cookie string for the destination test account.
func DestCookie() string {
	return "reddit_session=dest; token_v2=" + TestDestToken
}

// InitTestLoggers sets up discard loggers for tests.
func InitTestLoggers() {
	if config.InfoLogger != nil {
		return
	}
	config.InfoLogger = log.New(io.Discard, "", 0)
	config.ErrorLogger = log.New(io.Discard, "", 0)
	config.DebugLogger = log.New(io.Discard, "", 0)
	config.LoadConfig()
}

// InitTestLoggersFromEnv loads config from environment (for integration tests).
func InitTestLoggersFromEnv() {
	config.InfoLogger = log.New(os.Stdout, "INFO: ", log.LstdFlags)
	config.ErrorLogger = log.New(os.Stderr, "ERROR: ", log.LstdFlags)
	config.DebugLogger = log.New(os.Stdout, "DEBUG: ", log.LstdFlags)
	config.LoadConfig()
	httpclient.Configure(config.RedditOauthURL, config.RedditBaseURL)
}
