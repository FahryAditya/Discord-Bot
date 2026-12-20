package anime

import "testing"

func TestCleanSynopsis(t *testing.T) {
	raw := "<i>Hello</i><br>World ~!secret plot!~ end"
	got := CleanSynopsis(raw, 100)
	want := "Hello\nWorld [Spoiler] end"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}

	truncated := CleanSynopsis("1234567890", 7)
	if truncated != "1234..." {
		t.Fatalf("expected truncated '1234...', got %q", truncated)
	}
}
