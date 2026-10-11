//go:build windows

package spotify

import (
	"context"
	"fmt"
)

// smtcClient reads Spotify via Windows System Media Transport Controls (Win10/11).
// Metadata for the .exe (icon + VERSIONINFO): packaging/windows/README.md.
type smtcClient struct{}

func (smtcClient) Name() string { return "smtc" }

func (smtcClient) CurrentPlayback(ctx context.Context) (*PlaybackState, error) {
	_ = ctx
	return nil, fmt.Errorf("smtc: pendiente (Windows 10/11); ver packaging/windows y plan 02")
}

func newSMTCClient() (Client, error) {
	return smtcClient{}, nil
}

func newPlatformDefaultClient() (Client, error) {
	return newSMTCClient()
}
