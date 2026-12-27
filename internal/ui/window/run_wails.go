//go:build wails

package window

import (
	"context"

	"github.com/alanjmrt94/lyrify/frontend"
	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	"github.com/alanjmrt94/lyrify/internal/ui/wintray"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Run starts the dedicated Wails window.
func Run(client spotify.Client, provider lyrics.Provider, opts Options) error {
	app := newApp(client, provider, opts)
	return wails.Run(&options.App{
		Title:            "Lyrify",
		Width:            480,
		Height:           180,
		MinWidth:         240,
		MinHeight:        100,
		MaxWidth:         1600,
		MaxHeight:        720,
		BackgroundColour: &options.RGBA{R: 8, G: 10, B: 14, A: 230},
		AssetServer: &assetserver.Options{
			Assets: frontend.Assets,
		},
		OnStartup: func(ctx context.Context) {
			app.startup(ctx)
			wintray.SetWindowOptions(func() {
				runtime.WindowShow(ctx)
				runtime.EventsEmit(ctx, "open-settings", nil)
			})
		},
		OnShutdown: func(ctx context.Context) {
			_ = ctx
			wintray.SetWindowOptions(nil)
		},
		OnDomReady: func(ctx context.Context) {
			app.domReady(ctx)
			if opts.OpenSettings {
				runtime.EventsEmit(ctx, "open-settings", nil)
			}
		},
		Bind:       []interface{}{app},
		Windows: &windows.Options{
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
		},
		Linux: &linux.Options{
			WindowIsTranslucent: true,
		},
	})
}
