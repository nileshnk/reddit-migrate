package reddit

import "testing"

func TestChunkStringArray(t *testing.T) {
	input := []string{"a", "b", "c", "d", "e"}
	chunks := chunkStringArray(input, 2)
	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}
	if len(chunks[0]) != 2 || len(chunks[1]) != 2 || len(chunks[2]) != 1 {
		t.Fatalf("unexpected chunk sizes: %v", chunks)
	}
}

func TestChunkStringArrayInvalidSize(t *testing.T) {
	input := []string{"a", "b"}
	chunks := chunkStringArray(input, 0)
	if len(chunks) != 1 || len(chunks[0]) != 2 {
		t.Fatalf("invalid chunk size should return single chunk, got %v", chunks)
	}
}

func TestUnescapeHTMLEntities(t *testing.T) {
	got := unescapeHTMLEntities("https://example.com?a=1&amp;b=2")
	want := "https://example.com?a=1&b=2"
	if got != want {
		t.Fatalf("unescapeHTMLEntities() = %q, want %q", got, want)
	}
}
