//go:build wails

package window

import (
	"context"
	"fmt"
	"sync"

	"github.com/alanjmrt94/lyrify/internal/config"
	"github.com/alanjmrt94/lyrify/internal/i18n"
	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	lyrsync "github.com/alanjmrt94/lyrify/internal/sync"
	"github.com/alanjmrt94/lyrify/internal/translate"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// FrameDTO is the JSON payload sent to the frontend.
type FrameDTO struct {
	Track     string `json:"track"`
	Lyric     string `json:"lyric"`
	Playing   bool   `json:"playing"`
	LyricsErr string `json:"lyricsErr,omitempty"`
}

// UIDTO carries interface language strings for the window.
type UIDTO struct {
	Lang    string `json:"lang"`
	Waiting string `json:"waiting"`
	Prev    string `json:"prev"`
	Play    string `json:"play"`
	Pause   string `json:"pause"`
	Next    string `json:"next"`
}

// App is the Wails-bound backend for --window.
type App struct {
	ctx      context.Context
	client   spotify.Client
	provider lyrics.Provider
	engine   *lyrsync.Engine
	opts     Options
	waiting  string

	mu        sync.Mutex
	lastFrame FrameDTO
}

func newApp(client spotify.Client, provider lyrics.Provider, opts Options) *App {
	if client == nil {
		client = spotify.StubClient{}
	}
	if provider == nil {
		provider = lyrics.StubProvider{}
	}
	eng := lyrsync.NewEngine(client, provider)
	lang := opts.LyricsLanguage
	if lang == "" {
		lang = translate.LangOriginal
	}
	eng.SetLanguage(lang)

	uiLang := i18n.DetectOSLanguage()
	if cfg, err := config.Load(); err == nil {
		eng.SetOffsetMs(cfg.Overlay.LyricsOffsetMs)
		if opts.LyricsLanguage == "" {
			eng.SetLanguage(cfg.Overlay.LyricsLanguage)
		}
		if cfg.Overlay.UILanguage != "" {
			uiLang = cfg.Overlay.UILanguage
		}
	}
	i18n.SetLanguage(uiLang)

	app := &App{
		client:   client,
		provider: provider,
		engine:   eng,
		opts:     opts,
		waiting:  i18n.T("window.waiting"),
	}
	app.lastFrame = FrameDTO{
		Track: app.waiting,
		Lyric: "—",
	}
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go a.loop(ctx)
}

func (a *App) domReady(ctx context.Context) {
	a.mu.Lock()
	dto := a.lastFrame
	a.mu.Unlock()
	runtime.EventsEmit(ctx, "frame", dto)
	runtime.EventsEmit(ctx, "ui", a.GetUI())
}

func (a *App) loop(ctx context.Context) {
	frames := make(chan lyrsync.Frame, 8)
	go func() {
		_ = a.engine.Run(ctx, frames)
		close(frames)
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case frame, ok := <-frames:
			if !ok {
				return
			}
			dto := a.frameToDTO(frame)
			a.mu.Lock()
			a.lastFrame = dto
			a.mu.Unlock()
			runtime.EventsEmit(ctx, "frame", dto)
		}
	}
}

func (a *App) frameToDTO(frame lyrsync.Frame) FrameDTO {
	dto := FrameDTO{
		Lyric:     "—",
		LyricsErr: frame.LyricsErr,
	}
	if frame.State != nil {
		dto.Track = fmt.Sprintf("%s — %s", frame.State.Artist, frame.State.Title)
		dto.Playing = frame.State.IsPlaying
	} else {
		dto.Track = a.waiting
	}
	if frame.ActiveLine != "" {
		dto.Lyric = frame.ActiveLine
	} else if frame.LyricsErr != "" {
		dto.Lyric = frame.LyricsErr
	}
	return dto
}

// GetUI returns localized chrome strings.
func (a *App) GetUI() UIDTO {
	return UIDTO{
		Lang:    string(i18n.Language()),
		Waiting: i18n.T("window.waiting"),
		Prev:    i18n.T("window.prev"),
		Play:    i18n.T("window.play"),
		Pause:   i18n.T("window.pause"),
		Next:    i18n.T("window.next"),
	}
}

// GetFrame returns the latest cached snapshot for the UI.
func (a *App) GetFrame() FrameDTO {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lastFrame
}

// PlayPause toggles playback when the client supports Controller.
func (a *App) PlayPause() error {
	return a.control(func(c spotify.Controller, ctx context.Context) error {
		return c.PlayPause(ctx)
	})
}

// Next skips to the next track.
func (a *App) Next() error {
	return a.control(func(c spotify.Controller, ctx context.Context) error {
		return c.Next(ctx)
	})
}

// Previous goes to the previous track.
func (a *App) Previous() error {
	return a.control(func(c spotify.Controller, ctx context.Context) error {
		return c.Previous(ctx)
	})
}

func (a *App) control(fn func(spotify.Controller, context.Context) error) error {
	ctrl, ok := spotify.AsController(a.client)
	if !ok {
		return fmt.Errorf("controles no disponibles en esta fuente")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return fn(ctrl, ctx)
}
