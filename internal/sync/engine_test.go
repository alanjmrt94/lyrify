package sync

import (
	"testing"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
)

func TestActiveLineAt(t *testing.T) {
	song := &lyrics.SongLyrics{
		Synced: true,
		Lines: []lyrics.Line{
			{Text: "a", StartMs: 0, EndMs: 1000},
			{Text: "b", StartMs: 1000, EndMs: 2000},
			{Text: "c", StartMs: 2000, EndMs: 3000},
		},
	}

	idx, text := ActiveLineAt(song, 1500)
	if idx != 1 || text != "b" {
		t.Fatalf("got idx=%d text=%q, want 1 / b", idx, text)
	}
}
