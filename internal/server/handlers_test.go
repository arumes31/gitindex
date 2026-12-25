package server

import (
	"strings"
	"testing"

	"gitindex/internal/github"
)

func TestRepoDescriptionKeepsValidUTF8(t *testing.T) {
	// "é" is two bytes, so the 300-byte limit falls in its middle.
	got := repoDescription(github.Repo{Description: strings.Repeat("a", 299) + "é"}, "")
	if want := strings.Repeat("a", 299); got != want {
		t.Fatalf("repoDescription = %q, want %q", got, want)
	}
}
