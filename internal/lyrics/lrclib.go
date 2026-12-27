package lyrics

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/alanjmrt94/lyrify/internal/version"
)

const lrclibBaseURL = "https://lrclib.net"

func lrclibUA() string {
	v := version.Version
	if v == "" {
		v = "dev"
	}
	return "Lyrify v" + v + " (" + version.GitHubURL + ")"
}

// LRCLIBProvider fetches synced/plain lyrics from https://lrclib.net
type LRCLIBProvider struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewLRCLIBProvider() *LRCLIBProvider {
	return &LRCLIBProvider{
		BaseURL: lrclibBaseURL,
		HTTPClient: &http.Client{
			Timeout: 12 * time.Second,
		},
	}
}

func (p *LRCLIBProvider) Name() string { return "lrclib" }

type lrclibRecord struct {
	ID           int     `json:"id"`
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	AlbumName    string  `json:"albumName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  *string `json:"plainLyrics"`
	SyncedLyrics *string `json:"syncedLyrics"`
}

func (p *LRCLIBProvider) Fetch(ctx context.Context, q Query) (*SongLyrics, error) {
	if strings.TrimSpace(q.Title) == "" || strings.TrimSpace(q.Artist) == "" {
		return nil, fmt.Errorf("%w: faltan título o artista", ErrNotFound)
	}

	rec, err := p.get(ctx, q)
	if err != nil {
		if !errorsIsNotFound(err) {
			return nil, err
		}
		rec, err = p.searchBest(ctx, q)
		if err != nil {
			return nil, err
		}
	}

	return recordToSong(q.TrackID, rec)
}

func (p *LRCLIBProvider) get(ctx context.Context, q Query) (*lrclibRecord, error) {
	u, err := url.Parse(strings.TrimRight(p.base(), "/") + "/api/get")
	if err != nil {
		return nil, err
	}
	vals := url.Values{}
	vals.Set("track_name", q.Title)
	vals.Set("artist_name", primaryArtist(q.Artist))
	if album := strings.TrimSpace(q.Album); album != "" {
		vals.Set("album_name", album)
	}
	if sec := durationSeconds(q.DurationMs); sec > 0 {
		vals.Set("duration", strconv.Itoa(sec))
	}
	u.RawQuery = vals.Encode()

	var rec lrclibRecord
	status, err := p.doJSON(ctx, u.String(), &rec)
	if err != nil {
		return nil, err
	}
	if status == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("lrclib: GET /api/get status %d", status)
	}
	return &rec, nil
}

func (p *LRCLIBProvider) searchBest(ctx context.Context, q Query) (*lrclibRecord, error) {
	u, err := url.Parse(strings.TrimRight(p.base(), "/") + "/api/search")
	if err != nil {
		return nil, err
	}
	vals := url.Values{}
	vals.Set("track_name", q.Title)
	vals.Set("artist_name", primaryArtist(q.Artist))
	if album := strings.TrimSpace(q.Album); album != "" {
		vals.Set("album_name", album)
	}
	u.RawQuery = vals.Encode()

	var records []lrclibRecord
	status, err := p.doJSON(ctx, u.String(), &records)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("lrclib: GET /api/search status %d", status)
	}
	if len(records) == 0 {
		return nil, ErrNotFound
	}

	want := durationSeconds(q.DurationMs)
	best := pickSearchRecord(records, want)
	if best == nil {
		return nil, ErrNotFound
	}
	return best, nil
}

func pickSearchRecord(records []lrclibRecord, wantSec int) *lrclibRecord {
	if len(records) == 0 {
		return nil
	}
	best := &records[0]
	bestScore := durationScore(wantSec, best.Duration)
	bestHas := hasLyricsText(best)
	for i := 1; i < len(records); i++ {
		rec := &records[i]
		has := hasLyricsText(rec)
		score := durationScore(wantSec, rec.Duration)
		switch {
		case has && !bestHas:
			best, bestScore, bestHas = rec, score, true
		case has == bestHas && score < bestScore:
			best, bestScore = rec, score
		}
	}
	return best
}

func (p *LRCLIBProvider) doJSON(ctx context.Context, rawURL string, dest any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", lrclibUA())
	req.Header.Set("Accept", "application/json")

	client := p.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("lrclib: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusTooManyRequests {
		retry := res.Header.Get("Retry-After")
		return res.StatusCode, fmt.Errorf("lrclib: rate limit (Retry-After=%s)", retry)
	}

	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return res.StatusCode, err
	}
	if res.StatusCode == http.StatusNotFound {
		return res.StatusCode, nil
	}
	if res.StatusCode != http.StatusOK {
		return res.StatusCode, nil
	}
	if len(body) == 0 {
		return res.StatusCode, fmt.Errorf("lrclib: respuesta vacía")
	}
	if err := json.Unmarshal(body, dest); err != nil {
		return res.StatusCode, fmt.Errorf("lrclib: json: %w", err)
	}
	return res.StatusCode, nil
}

func (p *LRCLIBProvider) base() string {
	if p.BaseURL != "" {
		return p.BaseURL
	}
	return lrclibBaseURL
}

func recordToSong(trackID string, rec *lrclibRecord) (*SongLyrics, error) {
	if rec == nil {
		return nil, ErrNotFound
	}
	if rec.Instrumental {
		return &SongLyrics{
			TrackID: trackID,
			Source:  "lrclib",
			Synced:  false,
			Lines:   []Line{{Text: "(instrumental)", StartMs: 0}},
		}, nil
	}
	if rec.SyncedLyrics != nil && strings.TrimSpace(*rec.SyncedLyrics) != "" {
		lines := ParseLRC(*rec.SyncedLyrics)
		if len(lines) == 0 {
			return nil, fmt.Errorf("%w: LRC vacío tras parsear", ErrNotFound)
		}
		return &SongLyrics{TrackID: trackID, Source: "lrclib", Synced: true, Lines: lines}, nil
	}
	if rec.PlainLyrics != nil && strings.TrimSpace(*rec.PlainLyrics) != "" {
		lines := StaticLines(*rec.PlainLyrics)
		if len(lines) == 0 {
			return nil, ErrNotFound
		}
		return &SongLyrics{TrackID: trackID, Source: "lrclib-static", Synced: false, Lines: lines}, nil
	}
	return nil, ErrNotFound
}

func primaryArtist(artist string) string {
	artist = strings.TrimSpace(artist)
	for _, sep := range []string{",", ";", " / ", " feat.", " ft.", " Feat.", " Ft."} {
		if i := strings.Index(artist, sep); i > 0 {
			return strings.TrimSpace(artist[:i])
		}
	}
	return artist
}

func durationSeconds(ms int) int {
	if ms <= 0 {
		return 0
	}
	sec := ms / 1000
	if sec < 1 {
		return 1
	}
	return sec
}

func durationScore(wantSec int, got float64) float64 {
	if wantSec <= 0 {
		return 0
	}
	diff := float64(wantSec) - got
	if diff < 0 {
		diff = -diff
	}
	return diff
}

func hasLyricsText(rec *lrclibRecord) bool {
	if rec == nil || rec.Instrumental {
		return false
	}
	if rec.SyncedLyrics != nil && strings.TrimSpace(*rec.SyncedLyrics) != "" {
		return true
	}
	if rec.PlainLyrics != nil && strings.TrimSpace(*rec.PlainLyrics) != "" {
		return true
	}
	return false
}

func errorsIsNotFound(err error) bool {
	return err != nil && (err == ErrNotFound || strings.Contains(err.Error(), ErrNotFound.Error()))
}
