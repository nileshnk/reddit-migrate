package migration

import "testing"

func TestFilterSlice(t *testing.T) {
	source := []string{"a", "b", "c", "d"}
	remove := []string{"b", "d", "x"}
	got := filterSlice(source, remove)
	want := []string{"a", "c"}

	if len(got) != len(want) {
		t.Fatalf("filterSlice() len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("filterSlice()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFilterSliceEmpty(t *testing.T) {
	got := filterSlice([]string{"a"}, []string{})
	if len(got) != 1 || got[0] != "a" {
		t.Fatalf("filterSlice with empty remove = %v", got)
	}
}
