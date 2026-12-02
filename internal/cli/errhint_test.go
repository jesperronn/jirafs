package cli

import (
	"bytes"
	"errors"
	"testing"
)

func TestPrintErrorWithHint(t *testing.T) {
	var b bytes.Buffer
	printErrorWithHint(&b, "jirafs pull: ", errors.New("boom\n\nRun `jirafs doctor`"))
	if got, want := b.String(), "jirafs pull: boom\n\nRun jirafs doctor\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	b.Reset()
	printErrorWithHint(&b, "x: ", errors.New("plain"))
	if b.String() != "x: plain\n" {
		t.Fatalf("got %q", b.String())
	}
}
