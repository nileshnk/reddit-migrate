package auth

import "testing"

func TestParseTokenFromCookie(t *testing.T) {
	tests := []struct {
		name   string
		cookie string
		want   string
	}{
		{
			name:   "valid token_v2",
			cookie: "reddit_session=abc; token_v2=my-oauth-token; other=value",
			want:   "my-oauth-token",
		},
		{
			name:   "token_v2 only",
			cookie: "token_v2=standalone-token",
			want:   "standalone-token",
		},
		{
			name:   "missing token_v2",
			cookie: "reddit_session=abc; other=value",
			want:   "",
		},
		{
			name:   "empty token_v2 value",
			cookie: "token_v2=",
			want:   "",
		},
		{
			name:   "empty cookie",
			cookie: "",
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseTokenFromCookie(tt.cookie)
			if got != tt.want {
				t.Fatalf("ParseTokenFromCookie() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSafeSuffix(t *testing.T) {
	if got := SafeSuffix("abcdef", 3); got != "def" {
		t.Fatalf("SafeSuffix() = %q, want def", got)
	}
	if got := SafeSuffix("ab", 5); got != "ab" {
		t.Fatalf("SafeSuffix short string = %q, want ab", got)
	}
}
