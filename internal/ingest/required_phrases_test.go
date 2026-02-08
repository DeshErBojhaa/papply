package ingest

import (
	"reflect"
	"testing"
)

func TestExtractRequiredPhrases(t *testing.T) {
	input := `Please include the phrase: "blue sky".
You must use the word: teamwork.
Also mention the word "blue sky" again.
Add the code: "go-get".`

	got := ExtractRequiredPhrases(input)
	want := []string{"blue sky", "teamwork", "go-get"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected phrases: got %v want %v", got, want)
	}
}

func TestExtractRequiredPhrases_Empty(t *testing.T) {
	if got := ExtractRequiredPhrases(""); got != nil {
		t.Fatalf("expected nil for empty input, got %v", got)
	}
}
