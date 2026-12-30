package spotify

import (
	"context"
	"fmt"
	"net/http"
)

func (c *webAPIClient) PlayPause(ctx context.Context) error {
	st, err := c.CurrentPlayback(ctx)
	if err != nil {
		return err
	}
	if st != nil && st.IsPlaying {
		return c.playerCommand(ctx, http.MethodPut, "https://api.spotify.com/v1/me/player/pause")
	}
	return c.playerCommand(ctx, http.MethodPut, "https://api.spotify.com/v1/me/player/play")
}

func (c *webAPIClient) Next(ctx context.Context) error {
	return c.playerCommand(ctx, http.MethodPost, "https://api.spotify.com/v1/me/player/next")
}

func (c *webAPIClient) Previous(ctx context.Context) error {
	return c.playerCommand(ctx, http.MethodPost, "https://api.spotify.com/v1/me/player/previous")
}

func (c *webAPIClient) playerCommand(ctx context.Context, method, url string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.ensureToken(ctx); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("webapi: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		if err := c.refreshToken(ctx); err != nil {
			return err
		}
		req2, err := http.NewRequestWithContext(ctx, method, url, nil)
		if err != nil {
			return err
		}
		req2.Header.Set("Authorization", "Bearer "+c.token)
		resp2, err := c.http.Do(req2)
		if err != nil {
			return err
		}
		defer resp2.Body.Close()
		if resp2.StatusCode >= 300 && resp2.StatusCode != http.StatusNoContent {
			return fmt.Errorf("webapi: HTTP %d", resp2.StatusCode)
		}
		c.cached = nil
		return nil
	}
	if resp.StatusCode >= 300 && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("webapi: HTTP %d", resp.StatusCode)
	}
	c.cached = nil
	return nil
}
