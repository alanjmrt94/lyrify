//go:build windows

package spotify

import (
	"context"
	"fmt"
)

// smtcClient will read Spotify via Windows System Media Transport Controls.
type smtcClient struct{}

func (smtcClient) Name() string { return "smtc" }

func (smtcClient) CurrentPlayback(ctx context.Context) (*PlaybackState, error) {
	_ = ctx
	return nil, fmt.Errorf("smtc: cliente pendiente de implementación (ver plan 02)")
}

func newSMTCClient() (Client, error) {
	return smtcClient{}, nil
}

func newPlatformDefaultClient() (Client, error) {
	return newSMTCClient()
}
