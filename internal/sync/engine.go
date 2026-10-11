package sync

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	"github.com/alanjmrt94/lyrify/internal/translate"
)

// Frame is the UI-ready snapshot for a single update tick.
type Frame struct {
	State       *spotify.PlaybackState
	Lyrics      *lyrics.SongLyrics
	ActiveIndex int
	ActiveLine  string
	LyricsErr   string
}

// Engine keeps Spotify playback and lyric lines aligned.
type Engine struct {
	Spotify    spotify.Client
	Lyrics     lyrics.Provider
	Tick       time.Duration
	Translator translate.Translator
	Cache      *translate.Cache

	lang         atomic.Value // string: original|es
	forceRefresh atomic.Bool

	mu         sync.Mutex
	jobGen     uint64
	ready      *lyrics.SongLyrics // completed ES translation for readyTrack
	readyTrack string
	readyErr   string
}

// NewEngine builds an engine with sensible defaults (idioma original).
func NewEngine(s spotify.Client, l lyrics.Provider) *Engine {
	e := &Engine{
		Spotify: s,
		Lyrics:  l,
		Tick:    200 * time.Millisecond,
	}
	e.lang.Store(translate.LangOriginal)
	return e
}

// SetLanguage switches original/es. Reaplica traducción sobre el tema actual.
func (e *Engine) SetLanguage(lang string) {
	if e == nil {
		return
	}
	e.lang.Store(translate.NormalizeLang(lang))
	e.mu.Lock()
	e.ready = nil
	e.readyTrack = ""
	e.readyErr = ""
	e.jobGen++
	e.mu.Unlock()
	e.forceRefresh.Store(true)
}

// Language returns the current lyrics language mode.
func (e *Engine) Language() string {
	if e == nil {
		return translate.LangOriginal
	}
	if v, ok := e.lang.Load().(string); ok && v != "" {
		return v
	}
	return translate.LangOriginal
}

// ActiveLineAt returns the lyric line for the given playback position.
func ActiveLineAt(song *lyrics.SongLyrics, progressMs int) (int, string) {
	if song == nil || len(song.Lines) == 0 {
		return -1, ""
	}
	// Static (unsynced) lyrics: no timed highlight.
	if !song.Synced {
		return -1, ""
	}
	idx := -1
	text := ""
	for i, line := range song.Lines {
		if progressMs >= line.StartMs && (line.EndMs == 0 || progressMs < line.EndMs) {
			idx = i
			text = line.Text
		}
	}
	if idx == -1 {
		for i := len(song.Lines) - 1; i >= 0; i-- {
			if progressMs >= song.Lines[i].StartMs {
				return i, song.Lines[i].Text
			}
		}
	}
	return idx, text
}

// Run polls playback state and emits frames until the context is cancelled.
func (e *Engine) Run(ctx context.Context, out chan<- Frame) error {
	if e.Tick <= 0 {
		e.Tick = 200 * time.Millisecond
	}
	if e.Translator == nil {
		e.Translator = translate.NewGoogleTranslator()
	}
	if e.Cache == nil {
		if c, err := translate.NewCache(""); err == nil {
			e.Cache = c
		}
	}

	var (
		original  *lyrics.SongLyrics
		display   *lyrics.SongLyrics
		lyricsErr string
		lastTrack string
		lastLang  string
	)

	ticker := time.NewTicker(e.Tick)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			state, err := e.Spotify.CurrentPlayback(ctx)
			if err != nil {
				if errors.Is(err, spotify.ErrUnavailable) {
					continue
				}
				return err
			}
			if state == nil {
				continue
			}

			lang := e.Language()
			needTrack := state.TrackID != lastTrack
			needLang := lang != lastLang || e.forceRefresh.Swap(false)

			if needTrack {
				song, err := e.Lyrics.Fetch(ctx, lyrics.Query{
					TrackID:    state.TrackID,
					Title:      state.Title,
					Artist:     state.Artist,
					Album:      state.Album,
					DurationMs: state.DurationMs,
				})
				lyricsErr = ""
				e.clearReady()
				if err != nil {
					if errors.Is(err, lyrics.ErrNotFound) {
						original = nil
						display = nil
						lyricsErr = "sin letras para este tema"
					} else {
						return err
					}
				} else {
					original = song
					display = song
				}
				lastTrack = state.TrackID
				lastLang = ""
				needLang = true
			}

			if needLang {
				lastLang = lang
				display, lyricsErr = e.resolveDisplay(ctx, original, lang, state.TrackID)
			} else if lang == translate.LangES {
				// Pick up async translation when it finishes.
				if song, errMsg, ok := e.takeReady(state.TrackID); ok {
					if song != nil {
						display = song
						lyricsErr = ""
					} else if errMsg != "" {
						display = original
						lyricsErr = errMsg
					}
				}
			}

			idx, line := ActiveLineAt(display, state.ProgressMs)
			// While translating, prefer the status message over the English active line.
			active := line
			if lyricsErr == "Traduciendo…" {
				active = lyricsErr
			}
			select {
			case out <- Frame{
				State:       state,
				Lyrics:      display,
				ActiveIndex: idx,
				ActiveLine:  active,
				LyricsErr:   lyricsErr,
			}:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
}

func (e *Engine) clearReady() {
	e.mu.Lock()
	e.jobGen++
	e.ready = nil
	e.readyTrack = ""
	e.readyErr = ""
	e.mu.Unlock()
}

func (e *Engine) takeReady(trackID string) (*lyrics.SongLyrics, string, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.readyTrack != trackID {
		return nil, "", false
	}
	song := e.ready
	errMsg := e.readyErr
	if song == nil && errMsg == "" {
		return nil, "", false
	}
	// Consume one-shot error/result.
	e.ready = nil
	e.readyErr = ""
	// Keep readyTrack so we don't restart translation every tick; use song sticky via display.
	return song, errMsg, true
}

func (e *Engine) resolveDisplay(
	ctx context.Context,
	original *lyrics.SongLyrics,
	lang, trackID string,
) (*lyrics.SongLyrics, string) {
	if original == nil {
		return nil, ""
	}
	if lang != translate.LangES {
		return original, ""
	}

	texts := translate.ExtractTexts(original)
	if len(texts) == 0 {
		return original, ""
	}
	if !translate.LikelyEnglish(texts) {
		return original, "letra no parece inglés — mostrando original"
	}

	hash := translate.HashLines(original)
	if e.Cache != nil {
		if cached, ok := e.Cache.Get(trackID, hash); ok {
			if song, err := translate.WithTexts(original, cached); err == nil {
				return song, ""
			}
		}
	}

	e.mu.Lock()
	e.jobGen++
	gen := e.jobGen
	e.ready = nil
	e.readyTrack = trackID
	e.readyErr = ""
	e.mu.Unlock()

	go e.translateAsync(ctx, original, trackID, hash, texts, gen)
	return original, "Traduciendo…"
}

func (e *Engine) translateAsync(
	ctx context.Context,
	original *lyrics.SongLyrics,
	trackID, hash string,
	texts []string,
	gen uint64,
) {
	trCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	translated, err := e.Translator.Translate(trCtx, texts, "en", "es")

	e.mu.Lock()
	defer e.mu.Unlock()
	if gen != e.jobGen || e.readyTrack != trackID {
		return
	}
	if err != nil {
		e.ready = nil
		e.readyErr = "no se pudo traducir — mostrando original"
		return
	}
	song, err := translate.WithTexts(original, translated)
	if err != nil {
		e.ready = nil
		e.readyErr = "no se pudo traducir — mostrando original"
		return
	}
	if e.Cache != nil {
		_ = e.Cache.Put(trackID, hash, translated)
	}
	e.ready = song
	e.readyErr = ""
}
