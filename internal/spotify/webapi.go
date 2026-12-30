package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/alanjmrt94/lyrify/internal/version"
)

const (
	webAPIPlayerURL     = "https://api.spotify.com/v1/me/player"
	webAPIMinInterval   = 1200 * time.Millisecond
	webAPIHTTPTimeout   = 8 * time.Second
	webAPIAccessEnv     = "SPOTIFY_ACCESS_TOKEN"
	webAPIRefreshEnv    = "SPOTIFY_REFRESH_TOKEN"
	webAPIClientIDEnv   = "SPOTIFY_CLIENT_ID"
	webAPITokenFileName = "spotify-auth.json"
)

type webAPIClient struct {
	http     *http.Client
	token    string
	refresh  string
	clientID string

	mu         sync.Mutex
	cached     *PlaybackState
	cachedAt   time.Time
	retryAfter time.Time
}

type webAPIAuthFile struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	ClientID     string    `json:"clientId"`
	Expiry       time.Time `json:"expiry"`
}

func newWebAPIClient() (Client, error) {
	c := &webAPIClient{
		http: &http.Client{Timeout: webAPIHTTPTimeout},
	}
	c.token = strings.TrimSpace(os.Getenv(webAPIAccessEnv))
	c.refresh = strings.TrimSpace(os.Getenv(webAPIRefreshEnv))
	c.clientID = strings.TrimSpace(os.Getenv(webAPIClientIDEnv))
	if c.token == "" {
		if auth, err := loadWebAPIAuth(); err == nil {
			c.token = strings.TrimSpace(auth.AccessToken)
			if c.refresh == "" {
				c.refresh = strings.TrimSpace(auth.RefreshToken)
			}
			if c.clientID == "" {
				c.clientID = strings.TrimSpace(auth.ClientID)
			}
		}
	}
	if c.token == "" && c.refresh == "" {
		return nil, fmt.Errorf("fuente webapi: falta token. Exportá %s o ejecutá lyrify --spotify-login (hace falta %s)", webAPIAccessEnv, webAPIClientIDEnv)
	}
	return c, nil
}

func (c *webAPIClient) Name() string { return "webapi" }

func (c *webAPIClient) CurrentPlayback(ctx context.Context) (*PlaybackState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	if !c.retryAfter.IsZero() && now.Before(c.retryAfter) && c.cached != nil {
		return interpolateWebAPI(c.cached, c.cachedAt, now), nil
	}
	if c.cached != nil && now.Sub(c.cachedAt) < webAPIMinInterval {
		return interpolateWebAPI(c.cached, c.cachedAt, now), nil
	}

	state, err := c.fetchPlayer(ctx)
	if err != nil {
		if c.cached != nil {
			return interpolateWebAPI(c.cached, c.cachedAt, now), nil
		}
		return nil, err
	}
	c.cached = state
	c.cachedAt = now
	return clonePlayback(state), nil
}

func (c *webAPIClient) fetchPlayer(ctx context.Context) (*PlaybackState, error) {
	if err := c.ensureToken(ctx); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, webAPIPlayerURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", "Lyrify/"+version.Version+" ("+version.GitHubURL+")")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("webapi: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	switch resp.StatusCode {
	case http.StatusNoContent:
		return &PlaybackState{}, nil
	case http.StatusUnauthorized:
		if err := c.refreshToken(ctx); err != nil {
			return nil, fmt.Errorf("webapi: token vencido: %w", err)
		}
		return c.fetchPlayerAfterRefresh(ctx)
	case http.StatusTooManyRequests:
		wait := 2 * time.Second
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if sec, err := time.ParseDuration(ra + "s"); err == nil && sec > 0 {
				wait = sec
			}
		}
		c.retryAfter = time.Now().Add(wait)
		if c.cached != nil {
			return clonePlayback(c.cached), nil
		}
		return nil, fmt.Errorf("webapi: rate limit (429)")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("webapi: HTTP %d", resp.StatusCode)
	}
	return parseWebAPIPlayer(body)
}

func (c *webAPIClient) fetchPlayerAfterRefresh(ctx context.Context) (*PlaybackState, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, webAPIPlayerURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("webapi: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusNoContent {
		return &PlaybackState{}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("webapi: HTTP %d", resp.StatusCode)
	}
	return parseWebAPIPlayer(body)
}

func parseWebAPIPlayer(body []byte) (*PlaybackState, error) {
	var doc struct {
		ProgressMs int  `json:"progress_ms"`
		IsPlaying  bool `json:"is_playing"`
		Item       *struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			DurationMs int    `json:"duration_ms"`
			Album      struct {
				Name string `json:"name"`
			} `json:"album"`
			Artists []struct {
				Name string `json:"name"`
			} `json:"artists"`
		} `json:"item"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("webapi: json: %w", err)
	}
	if doc.Item == nil {
		return &PlaybackState{IsPlaying: doc.IsPlaying, ProgressMs: doc.ProgressMs}, nil
	}
	artist := ""
	if len(doc.Item.Artists) > 0 {
		artist = doc.Item.Artists[0].Name
	}
	id := doc.Item.ID
	if id != "" {
		id = "spotify:track:" + id
	}
	return &PlaybackState{
		TrackID:    id,
		Title:      doc.Item.Name,
		Artist:     artist,
		Album:      doc.Item.Album.Name,
		DurationMs: doc.Item.DurationMs,
		ProgressMs: doc.ProgressMs,
		IsPlaying:  doc.IsPlaying,
	}, nil
}

func interpolateWebAPI(state *PlaybackState, sampledAt, now time.Time) *PlaybackState {
	out := clonePlayback(state)
	if out == nil || !out.IsPlaying {
		return out
	}
	delta := int(now.Sub(sampledAt) / time.Millisecond)
	if delta > 0 {
		out.ProgressMs += delta
		if out.DurationMs > 0 && out.ProgressMs > out.DurationMs {
			out.ProgressMs = out.DurationMs
		}
	}
	return out
}

func clonePlayback(s *PlaybackState) *PlaybackState {
	if s == nil {
		return nil
	}
	cp := *s
	return &cp
}
