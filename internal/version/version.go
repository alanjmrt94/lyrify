package version

import (
	_ "embed"
	"strings"
)

//go:embed VERSION.txt
var embedded string

// Version is the SemVer of this build (from VERSION.txt / root VERSION).
var Version = strings.TrimSpace(embedded)

// Author is the primary maintainer identity.
const (
	AuthorName   = "alanjmrt94"
	AuthorEmail  = "alanjmartinez94@gmail.com"
	GitHubURL    = "https://github.com/alanjmrt94/lyrify"
	LaunchpadURL = "https://launchpad.net/~alanjmrt94"
)
