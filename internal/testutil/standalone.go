package testutil

import (
	"net"
	"net/http"
	"strings"

	"github.com/nileshnk/reddit-migrate/internal/httpclient"
)

// StandaloneFakeReddit runs a fake Reddit server outside of tests.
type StandaloneFakeReddit struct {
	FakeReddit
	baseURL string
	server  *http.Server
}

// StartStandaloneFakeReddit starts a fake Reddit server on an ephemeral port.
func StartStandaloneFakeReddit() (*StandaloneFakeReddit, error) {
	InitTestLoggers()

	fr := &StandaloneFakeReddit{}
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

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	fr.baseURL = "http://" + ln.Addr().String()
	fr.server = &http.Server{Handler: mux}
	go fr.server.Serve(ln)
	ConfigureHTTPClientForBaseURL(fr.baseURL)
	return fr, nil
}

// ConfigureHTTPClientForBaseURL configures httpclient for a single base URL.
func ConfigureHTTPClientForBaseURL(baseURL string) {
	base := strings.TrimRight(baseURL, "/")
	httpclient.Configure(base, base)
	httpclient.ResetHTTP()
}

// Close shuts down the standalone fake Reddit server.
func (fr *StandaloneFakeReddit) Close() error {
	return fr.server.Close()
}

// URL returns the base URL of the fake Reddit server.
func (fr *StandaloneFakeReddit) URL() string {
	return fr.baseURL
}
