package httpclient

import "testing"

func TestOAuthURL(t *testing.T) {
	c := &Client{OAuthBase: "http://fake-oauth.test", WebBase: "http://fake-web.test"}
	if got := c.OAuthURL("/api/v1/me"); got != "http://fake-oauth.test/api/v1/me" {
		t.Fatalf("OAuthURL() = %q", got)
	}
	if got := c.OAuthURL("subreddits/mine.json"); got != "http://fake-oauth.test/subreddits/mine.json" {
		t.Fatalf("OAuthURL without slash = %q", got)
	}
}

func TestWebURL(t *testing.T) {
	c := &Client{OAuthBase: "http://fake-oauth.test", WebBase: "http://fake-web.test"}
	if got := c.WebURL("/api/me.json"); got != "http://fake-web.test/api/me.json" {
		t.Fatalf("WebURL() = %q", got)
	}
}

func TestConfigure(t *testing.T) {
	Configure("http://oauth.test/", "http://web.test/")
	if Default.OAuthBase != "http://oauth.test" || Default.WebBase != "http://web.test" {
		t.Fatalf("Configure() failed: oauth=%q web=%q", Default.OAuthBase, Default.WebBase)
	}
	Configure("https://oauth.reddit.com", "https://www.reddit.com")
}
