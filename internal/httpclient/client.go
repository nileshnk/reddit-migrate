package httpclient

import (
	"net/http"
	"strings"
)

// Client wraps HTTP calls to Reddit with configurable base URLs.
type Client struct {
	HTTP      *http.Client
	OAuthBase string
	WebBase   string
}

// Default is the package-level Reddit HTTP client used by auth, reddit, and worker packages.
var Default = &Client{
	HTTP:      http.DefaultClient,
	OAuthBase: "https://oauth.reddit.com",
	WebBase:   "https://www.reddit.com",
}

// Configure updates Default client bases from application config.
func Configure(oauthBase, webBase string) {
	Default.OAuthBase = strings.TrimRight(oauthBase, "/")
	Default.WebBase = strings.TrimRight(webBase, "/")
	if Default.HTTP == nil {
		Default.HTTP = http.DefaultClient
	}
}

// SetHTTP replaces the underlying HTTP client (used in tests).
func SetHTTP(client *http.Client) {
	Default.HTTP = client
}

// ResetHTTP restores the default HTTP client.
func ResetHTTP() {
	Default.HTTP = http.DefaultClient
}

// Do executes an HTTP request using the configured client.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	if c.HTTP == nil {
		c.HTTP = http.DefaultClient
	}
	return c.HTTP.Do(req)
}

// OAuthURL builds a full URL for an OAuth Reddit API path.
func (c *Client) OAuthURL(path string) string {
	return c.OAuthBase + ensureLeadingSlash(path)
}

// WebURL builds a full URL for a www.reddit.com path.
func (c *Client) WebURL(path string) string {
	return c.WebBase + ensureLeadingSlash(path)
}

func ensureLeadingSlash(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	return "/" + path
}
