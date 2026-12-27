package sync

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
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

type netFailLyrics struct{}

func (netFailLyrics) Name() string { return "fail" }

func (netFailLyrics) Fetch(ctx context.Context, q lyrics.Query) (*lyrics.SongLyrics, error) {
	_ = ctx
	_ = q
	return nil, errors.New("network down")
}

func TestEngineSurvivesLyricsNetworkError(t *testing.T) {
	e := NewEngine(spotify.StubClient{}, netFailLyrics{})
	e.Tick = 15 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	frames := make(chan Frame, 8)
	errCh := make(chan error, 1)
	go func() { errCh <- e.Run(ctx, frames) }()

	deadline := time.After(100 * time.Millisecond)
	saw := false
	for !saw {
		select {
		case f := <-frames:
			if f.LyricsErr == "No se pudieron cargar las letras" {
				saw = true
			}
		case <-deadline:
			t.Fatal("no frame with transient lyrics error")
		}
	}
	cancel()
	err := <-errCh
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("engine stopped: %v", err)
	}
}
