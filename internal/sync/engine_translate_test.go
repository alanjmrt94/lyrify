package sync

import (
	"context"
	"testing"
	"time"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	"github.com/alanjmrt94/lyrify/internal/translate"
)

type stubPlayback struct {
	state *spotify.PlaybackState
}

func (s stubPlayback) Name() string { return "stub" }
func (s stubPlayback) CurrentPlayback(ctx context.Context) (*spotify.PlaybackState, error) {
	return s.state, nil
}

type stubLyrics struct {
	song *lyrics.SongLyrics
}

func (s stubLyrics) Name() string { return "stub" }
func (s stubLyrics) Fetch(ctx context.Context, q lyrics.Query) (*lyrics.SongLyrics, error) {
	return s.song, nil
}

type stubTranslator struct {
	out []string
	err error
}

func (s stubTranslator) Translate(ctx context.Context, texts []string, sourceLang, targetLang string) ([]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	out := make([]string, len(texts))
	for i := range texts {
		if i < len(s.out) {
			out[i] = s.out[i]
		} else {
			out[i] = "T:" + texts[i]
		}
	}
	return out, nil
}

func TestEngineTranslatesEnglishLyrics(t *testing.T) {
	song := &lyrics.SongLyrics{
		TrackID: "t1",
		Source:  "stub",
		Synced:  true,
		Lines: []lyrics.Line{
			{Text: "I love rock and roll", StartMs: 0, EndMs: 5000},
			{Text: "So put another dime in the jukebox, baby", StartMs: 5000, EndMs: 0},
		},
	}
	client := stubPlayback{state: &spotify.PlaybackState{
		TrackID: "t1", Title: "Song", Artist: "Artist", ProgressMs: 1000, IsPlaying: true,
	}}
	engine := NewEngine(client, stubLyrics{song: song})
	engine.Tick = 20 * time.Millisecond
	engine.Translator = stubTranslator{out: []string{"Me encanta el rock and roll", "Pon otra moneda"}}
	engine.Cache = &translate.Cache{Dir: t.TempDir()}
	engine.SetLanguage(translate.LangES)
	engine.SetOffsetMs(0)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	frames := make(chan Frame, 8)
	go func() { _ = engine.Run(ctx, frames) }()

	deadline := time.After(2 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("timeout waiting for translated line")
		case fr := <-frames:
			if fr.ActiveLine == "Me encanta el rock and roll" {
				return
			}
		}
	}
}
