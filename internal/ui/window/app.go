//go:build wails

package window

import (
	"context"
	"fmt"
	"os"
	"os/exec"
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
	Lang            string `json:"lang"`
	Waiting         string `json:"waiting"`
	Prev            string `json:"prev"`
	Play            string `json:"play"`
	Pause           string `json:"pause"`
	Next            string `json:"next"`
	Settings        string `json:"settings"`
	Translate       string `json:"translate"`
	TranslateOn     string `json:"translateOn"`
	TranslateOff    string `json:"translateOff"`
	Apply           string `json:"apply"`
	Close           string `json:"close"`
	LyricsLang      string `json:"lyricsLang"`
	UILang          string `json:"uiLangLabel"`
	UILangAuto      string `json:"uiLangAuto"`
	Offset          string `json:"offset"`
	FontSize        string `json:"fontSize"`
	Multiline       string `json:"multiline"`
	LaunchOverlay   string `json:"launchOverlay"`
	TranslateActive bool   `json:"translateActive"`
	TipPrev         string `json:"tipPrev"`
	TipPlay         string `json:"tipPlay"`
	TipPause        string `json:"tipPause"`
	TipNext         string `json:"tipNext"`
	TipSettings     string `json:"tipSettings"`
	TipTranslate    string `json:"tipTranslate"`
	TipOverlay      string `json:"tipOverlay"`
}

// SettingsDTO is the editable subset for the window settings panel.
type SettingsDTO struct {
	LyricsLanguage  string `json:"lyricsLanguage"`
	UILanguage      string `json:"uiLanguage"`
	LyricsOffsetMs  int    `json:"lyricsOffsetMs"`
	FontSize        int    `json:"fontSize"`
	Multiline       bool   `json:"multiline"`
	ClickThrough    bool   `json:"clickThrough"`
	TranslateActive bool   `json:"translateActive"`
}

// App is the Wails-bound backend for --window.
type App struct {
	ctx      context.Context
	client   spotify.Client
	provider lyrics.Provider
	engine   *lyrsync.Engine
	opts     Options
	waiting  string

	mu         sync.Mutex
	lastFrame  FrameDTO
	preferLang string // último idioma de traducción (para el toggle)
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

	uiLang := i18n.UILangAuto
	prefer := translate.LangES
	if cfg, err := config.Load(); err == nil {
		eng.SetOffsetMs(cfg.Overlay.LyricsOffsetMs)
		if opts.LyricsLanguage == "" {
			eng.SetLanguage(cfg.Overlay.LyricsLanguage)
			lang = cfg.Overlay.LyricsLanguage
		}
		uiLang = cfg.Overlay.UILanguage
		if n := translate.NormalizeLang(cfg.Overlay.LyricsLanguage); n != translate.LangOriginal {
			prefer = n
		} else if i18n.ResolveUILang(uiLang) == "en" {
			prefer = translate.LangEN
		}
	} else if i18n.ResolveUILang(uiLang) == "en" {
		prefer = translate.LangEN
	}
	i18n.SetLanguage(uiLang)

	app := &App{
		client:     client,
		provider:   provider,
		engine:     eng,
		opts:       opts,
		waiting:    i18n.T("window.waiting"),
		preferLang: prefer,
	}
	app.lastFrame = FrameDTO{
		Track: app.waiting,
		Lyric: "—",
	}
	_ = lang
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
	runtime.EventsEmit(ctx, "settings", a.GetSettings())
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
	} else if frame.Lyrics != nil && !frame.Lyrics.Synced && len(frame.Lyrics.Lines) > 0 {
		dto.Lyric = frame.Lyrics.Lines[0].Text
	}
	return dto
}

func (a *App) currentLyricsLang() string {
	if a.engine == nil {
		return translate.LangOriginal
	}
	return a.engine.Language()
}

func (a *App) translateActive() bool {
	return translate.NormalizeLang(a.currentLyricsLang()) != translate.LangOriginal
}

// GetUI returns localized chrome strings.
func (a *App) GetUI() UIDTO {
	active := a.translateActive()
	tipTranslate := i18n.T("window.tip.translate.on")
	if active {
		tipTranslate = i18n.T("window.tip.translate.off")
	}
	return UIDTO{
		Lang:            string(i18n.Language()),
		Waiting:         i18n.T("window.waiting"),
		Prev:            i18n.T("window.prev"),
		Play:            i18n.T("window.play"),
		Pause:           i18n.T("window.pause"),
		Next:            i18n.T("window.next"),
		Settings:        i18n.T("window.settings"),
		Translate:       i18n.T("window.translate"),
		TranslateOn:     i18n.T("window.translate.on"),
		TranslateOff:    i18n.T("window.translate.off"),
		Apply:           i18n.T("apply"),
		Close:           i18n.T("close"),
		LyricsLang:      i18n.T("lyrics.lang"),
		UILang:          i18n.T("ui.lang"),
		UILangAuto:      i18n.T("ui.lang.auto"),
		Offset:          i18n.T("lyrics.offset"),
		FontSize:        i18n.T("font.size"),
		Multiline:       i18n.T("lyrics.multiline"),
		LaunchOverlay:   i18n.T("window.launchOverlay"),
		TranslateActive: active,
		TipPrev:         i18n.T("window.tip.prev"),
		TipPlay:         i18n.T("window.tip.play"),
		TipPause:        i18n.T("window.tip.pause"),
		TipNext:         i18n.T("window.tip.next"),
		TipSettings:     i18n.T("window.tip.settings"),
		TipTranslate:    tipTranslate,
		TipOverlay:      i18n.T("window.tip.overlay"),
	}
}

// GetSettings returns persisted window-relevant preferences.
func (a *App) GetSettings() SettingsDTO {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	return SettingsDTO{
		LyricsLanguage:  cfg.Overlay.LyricsLanguage,
		UILanguage:      cfg.Overlay.UILanguage,
		LyricsOffsetMs:  cfg.Overlay.LyricsOffsetMs,
		FontSize:        cfg.Overlay.FontSize,
		Multiline:       cfg.Overlay.Multiline,
		ClickThrough:    cfg.Overlay.ClickThrough,
		TranslateActive: a.translateActive(),
	}
}

// SaveSettings persists preferences and applies them live.
func (a *App) SaveSettings(in SettingsDTO) error {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	lang := translate.NormalizeLang(in.LyricsLanguage)
	cfg.Overlay.LyricsLanguage = lang
	cfg.Overlay.UILanguage = i18n.NormalizeUILang(in.UILanguage)
	cfg.Overlay.LyricsOffsetMs = in.LyricsOffsetMs
	cfg.Overlay.FontSize = in.FontSize
	cfg.Overlay.Multiline = in.Multiline
	cfg.Overlay.ClickThrough = in.ClickThrough
	if err := config.Save(cfg); err != nil {
		return err
	}
	if lang != translate.LangOriginal {
		a.preferLang = lang
	}
	i18n.SetLanguage(cfg.Overlay.UILanguage)
	a.waiting = i18n.T("window.waiting")
	if a.engine != nil {
		a.engine.SetLanguage(cfg.Overlay.LyricsLanguage)
		a.engine.SetOffsetMs(cfg.Overlay.LyricsOffsetMs)
	}
	a.emitUIAndSettings()
	return nil
}

// ToggleTranslate switches between original lyrics and the preferred translate language.
func (a *App) ToggleTranslate() (SettingsDTO, error) {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	cur := translate.NormalizeLang(cfg.Overlay.LyricsLanguage)
	next := translate.LangOriginal
	if cur == translate.LangOriginal {
		next = a.preferLang
		if next == "" || next == translate.LangOriginal {
			next = translate.LangES
		}
	} else {
		a.preferLang = cur
		next = translate.LangOriginal
	}
	cfg.Overlay.LyricsLanguage = next
	if err := config.Save(cfg); err != nil {
		return SettingsDTO{}, err
	}
	if a.engine != nil {
		a.engine.SetLanguage(next)
	}
	a.emitUIAndSettings()
	return a.GetSettings(), nil
}

// LaunchOverlay starts the floating GTK overlay in a new process (same binary, --overlay).
func (a *App) LaunchOverlay() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "--overlay")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("no se pudo abrir el overlay: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func (a *App) emitUIAndSettings() {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, "ui", a.GetUI())
	runtime.EventsEmit(a.ctx, "settings", a.GetSettings())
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
