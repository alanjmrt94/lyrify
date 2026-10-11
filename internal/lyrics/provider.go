package lyrics

import (
	"context"
	"errors"
)

// ErrNotFound means no lyrics matched the query.
var ErrNotFound = errors.New("letras no encontradas")

// Query describes the track we want lyrics for.
type Query struct {
	TrackID    string
	Title      string
	Artist     string
	Album      string
	DurationMs int
}

// Line is a single timed lyric line.
type Line struct {
	Text    string
	StartMs int
	EndMs   int
}

// SongLyrics holds synchronized (or static) lyrics for a track.
type SongLyrics struct {
	TrackID string
	Lines   []Line
	Source  string
	Synced  bool
}

// Provider resolves lyrics for a track.
type Provider interface {
	Name() string
	Fetch(ctx context.Context, q Query) (*SongLyrics, error)
}

// StubProvider returns sample lyrics for offline demos.
type StubProvider struct{}

func (StubProvider) Name() string { return "stub" }

func (StubProvider) Fetch(ctx context.Context, q Query) (*SongLyrics, error) {
	_ = ctx
	return &SongLyrics{
		TrackID: q.TrackID,
		Source:  "stub",
		Synced:  true,
		Lines: []Line{
			{Text: "Primera línea de ejemplo", StartMs: 0, EndMs: 4000},
			{Text: "Segunda línea de ejemplo", StartMs: 4000, EndMs: 8000},
			{Text: "Tercera línea de ejemplo", StartMs: 8000, EndMs: 12000},
		},
	}, nil
}
