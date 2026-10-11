//go:build wails

package window

import (
	"github.com/alanjmrt94/lyrify/frontend"
	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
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
		OnStartup: app.startup,
		OnDomReady: app.domReady,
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
