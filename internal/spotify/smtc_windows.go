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
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state, err := smtcReadPlayback()
	if err != nil {
		return nil, err
	}
	return state, nil
}

func (smtcClient) PlayPause(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := smtcControl("playpause"); err != nil {
		return fmt.Errorf("smtc playpause: %w", err)
	}
	return nil
}

func (smtcClient) Next(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := smtcControl("next"); err != nil {
		return fmt.Errorf("smtc next: %w", err)
	}
	return nil
}

func (smtcClient) Previous(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := smtcControl("previous"); err != nil {
		return fmt.Errorf("smtc previous: %w", err)
	}
	return nil
}

func newSMTCClient() (Client, error) {
	return smtcClient{}, nil
}

func newPlatformDefaultClient() (Client, error) {
	return newSMTCClient()
}
