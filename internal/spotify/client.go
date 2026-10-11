package spotify

import "context"

// PlaybackState describes the track currently playing on Spotify.
type PlaybackState struct {
	TrackID    string
	Title      string
	Artist     string
	Album      string
	DurationMs int
	ProgressMs int
	IsPlaying  bool
}

// Client fetches playback state from a platform-specific source
// (MPRIS, SMTC, or optionally the Spotify Web API).
type Client interface {
	CurrentPlayback(ctx context.Context) (*PlaybackState, error)
	Name() string
}

// StubClient is a placeholder for tests and environments without a live source.
type StubClient struct{}

func (StubClient) Name() string { return "stub" }

func (StubClient) CurrentPlayback(ctx context.Context) (*PlaybackState, error) {
	_ = ctx
	return &PlaybackState{
		TrackID:    "stub",
		Title:      "Canción de ejemplo",
		Artist:     "Artista de ejemplo",
		DurationMs: 180_000,
		ProgressMs: 12_000,
		IsPlaying:  true,
	}, nil
}

func (StubClient) PlayPause(ctx context.Context) error { _ = ctx; return nil }
func (StubClient) Next(ctx context.Context) error      { _ = ctx; return nil }
func (StubClient) Previous(ctx context.Context) error  { _ = ctx; return nil }
