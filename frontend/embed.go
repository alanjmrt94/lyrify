//go:build wails

package frontend

import "embed"

// Assets is the static UI for the Wails window mode.
//
//go:embed index.html src/main.js src/style.css
var Assets embed.FS
