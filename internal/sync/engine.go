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

	lang         atomic.Value // string
	offsetMs     atomic.Int32
	forceRefresh atomic.Bool

	mu         sync.Mutex
	jobGen     uint64
	ready      *lyrics.SongLyrics
	readyTrack string
	readyErr   string

	lyricsGen   uint64
	lyricsReady *lyrics.SongLyrics
	lyricsTrack string
	lyricsErr   string
	lyricsDone  bool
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

// SetLanguage switches display language. Reaplica traducción sobre el tema actual.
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

// SetOffsetMs sets lyric timing offset (negative = show earlier).
func (e *Engine) SetOffsetMs(ms int) {
	if e == nil {
		return
	}
	if ms < -10_000 {
		ms = -10_000
	}
	if ms > 10_000 {
		ms = 10_000
	}
	e.offsetMs.Store(int32(ms))
}

// OffsetMs returns the current lyric timing offset.
func (e *Engine) OffsetMs() int {
	if e == nil {
		return 0
	}
	return int(e.offsetMs.Load())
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
				if ctx.Err() != nil {
					return ctx.Err()
				}
				// Spotify cerrado u error transitorio de MPRIS/SMTC: no tumbar la UI.
				continue
			}
			if state == nil {
				continue
			}

			lang := e.Language()
			needTrack := state.TrackID != lastTrack
			needLang := lang != lastLang || e.forceRefresh.Swap(false)

			if needTrack {
				lyricsErr = "Cargando letras…"
				original = nil
				display = nil
				e.clearReady()
				e.startLyricsFetch(ctx, state)
				lastTrack = state.TrackID
				lastLang = ""
				needLang = false
			}

			if song, errMsg, ok := e.takeLyricsReady(state.TrackID); ok {
				if song != nil {
					original = song
					display = song
					lyricsErr = ""
					needLang = true
				} else {
					original = nil
					display = nil
					lyricsErr = errMsg
				}
			}

			if needLang {
				lastLang = lang
				if original == nil {
					display = nil
				} else {
					display, lyricsErr = e.resolveDisplay(ctx, original, lang, state.TrackID)
				}
			} else if lang != translate.LangOriginal {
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

			progress := state.ProgressMs + e.OffsetMs()
			if progress < 0 {
				progress = 0
			}
			idx, line := ActiveLineAt(display, progress)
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
	e.lyricsGen++
	e.lyricsReady = nil
	e.lyricsTrack = ""
	e.lyricsErr = ""
	e.lyricsDone = false
	e.mu.Unlock()
}

func (e *Engine) startLyricsFetch(ctx context.Context, state *spotify.PlaybackState) {
	if e == nil || state == nil {
		return
	}
	e.mu.Lock()
	e.lyricsGen++
	gen := e.lyricsGen
	trackID := state.TrackID
	e.lyricsTrack = trackID
	e.lyricsReady = nil
	e.lyricsErr = ""
	e.lyricsDone = false
	e.mu.Unlock()

	q := lyrics.Query{
		TrackID:    state.TrackID,
		Title:      state.Title,
		Artist:     state.Artist,
		Album:      state.Album,
		DurationMs: state.DurationMs,
	}
	go e.fetchLyricsAsync(ctx, q, trackID, gen)
}

func (e *Engine) fetchLyricsAsync(ctx context.Context, q lyrics.Query, trackID string, gen uint64) {
	fetchCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	song, err := e.Lyrics.Fetch(fetchCtx, q)

	e.mu.Lock()
	defer e.mu.Unlock()
	if gen != e.lyricsGen || e.lyricsTrack != trackID {
		return
	}
	e.lyricsDone = true
	if err != nil {
		e.lyricsReady = nil
		if errors.Is(err, lyrics.ErrNotFound) {
			e.lyricsErr = "Sin letras para este tema"
		} else {
			e.lyricsErr = "No se pudieron cargar las letras"
		}
		return
	}
	e.lyricsReady = song
	e.lyricsErr = ""
}

func (e *Engine) takeLyricsReady(trackID string) (*lyrics.SongLyrics, string, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.lyricsDone || e.lyricsTrack != trackID {
		return nil, "", false
	}
	song := e.lyricsReady
	errMsg := e.lyricsErr
	e.lyricsDone = false
	e.lyricsReady = nil
	e.lyricsErr = ""
	return song, errMsg, true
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
	e.ready = nil
	e.readyErr = ""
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
	if lang == translate.LangOriginal {
		return original, ""
	}

	texts := translate.ExtractTexts(original)
	if len(texts) == 0 {
		return original, ""
	}
	if translate.AlreadyTargetLang(texts, lang) {
		return original, "Letra ya parece " + lang + " — mostrando original"
	}

	hash := translate.HashLines(original)
	if e.Cache != nil {
		if cached, ok := e.Cache.Get(trackID, hash, lang); ok {
			if song, err := translate.WithTexts(original, cached, lang); err == nil {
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

	go e.translateAsync(ctx, original, trackID, hash, lang, texts, gen)
	return original, "Traduciendo…"
}

func (e *Engine) translateAsync(
	ctx context.Context,
	original *lyrics.SongLyrics,
	trackID, hash, lang string,
	texts []string,
	gen uint64,
) {
	trCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	translated, err := translate.TranslateLinesTo(trCtx, e.Translator, texts, lang)

	e.mu.Lock()
	defer e.mu.Unlock()
	if gen != e.jobGen || e.readyTrack != trackID {
		return
	}
	if err != nil {
		e.ready = nil
		e.readyErr = "No se pudo traducir — mostrando original"
		return
	}
	song, err := translate.WithTexts(original, translated, lang)
	if err != nil {
		e.ready = nil
		e.readyErr = "No se pudo traducir — mostrando original"
		return
	}
	if e.Cache != nil {
		_ = e.Cache.Put(trackID, hash, lang, translated)
	}
	e.ready = song
	e.readyErr = ""
}
