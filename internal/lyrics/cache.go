package lyrics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// DiskCache guarda letras ya resueltas en disco, indexadas por TrackID.
type DiskCache struct {
	Dir string
}

type lyricsCacheFile struct {
	TrackID string `json:"trackId"`
	Source  string `json:"source"`
	Synced  bool   `json:"synced"`
	Lines   []Line `json:"lines"`
}

// DefaultLyricsCacheDir returns ~/.cache/lyrify/lyrics (or OS equivalent).
func DefaultLyricsCacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "lyrify", "lyrics"), nil
}

// NewDiskCache uses dir, or the default cache directory when empty.
func NewDiskCache(dir string) (*DiskCache, error) {
	if strings.TrimSpace(dir) == "" {
		var err error
		dir, err = DefaultLyricsCacheDir()
		if err != nil {
			return nil, err
		}
	}
	return &DiskCache{Dir: dir}, nil
}

// CachedProvider sirve primero el disco y, si falta, delega al provider interno.
type CachedProvider struct {
	Inner Provider
	Cache *DiskCache
	mu    sync.Mutex
}

// WrapDiskCache envuelve p con caché en disco. Si no hay directorio, devuelve p.
func WrapDiskCache(p Provider) Provider {
	if p == nil {
		return p
	}
	c, err := NewDiskCache("")
	if err != nil {
		return p
	}
	return &CachedProvider{Inner: p, Cache: c}
}

func (p *CachedProvider) Name() string {
	if p == nil || p.Inner == nil {
		return "cache"
	}
	return p.Inner.Name()
}

func (p *CachedProvider) Fetch(ctx context.Context, q Query) (*SongLyrics, error) {
	if p == nil || p.Inner == nil {
		return nil, ErrNotFound
	}
	if song, ok := p.Cache.Get(q); ok {
		return song, nil
	}
	song, err := p.Inner.Fetch(ctx, q)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	_ = p.Cache.Put(q, song)
	p.mu.Unlock()
	return song, nil
}

// Get returns cached lyrics when the cache key matches.
func (c *DiskCache) Get(q Query) (*SongLyrics, bool) {
	if c == nil {
		return nil, false
	}
	key := lyricsCacheKey(q)
	if key == "" {
		return nil, false
	}
	data, err := os.ReadFile(c.pathFor(key))
	if err != nil {
		return nil, false
	}
	var doc lyricsCacheFile
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, false
	}
	if len(doc.Lines) == 0 {
		return nil, false
	}
	lines := make([]Line, len(doc.Lines))
	copy(lines, doc.Lines)
	trackID := q.TrackID
	if trackID == "" {
		trackID = doc.TrackID
	}
	return &SongLyrics{
		TrackID: trackID,
		Source:  doc.Source,
		Synced:  doc.Synced,
		Lines:   lines,
	}, true
}

// Put writes resolved lyrics for the query key.
func (c *DiskCache) Put(q Query, song *SongLyrics) error {
	if c == nil || song == nil || len(song.Lines) == 0 {
		return nil
	}
	key := lyricsCacheKey(q)
	if key == "" {
		return nil
	}
	if err := os.MkdirAll(c.Dir, 0o755); err != nil {
		return err
	}
	doc := lyricsCacheFile{
		TrackID: song.TrackID,
		Source:  song.Source,
		Synced:  song.Synced,
		Lines:   song.Lines,
	}
	if doc.TrackID == "" {
		doc.TrackID = q.TrackID
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	path := c.pathFor(key)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (c *DiskCache) pathFor(key string) string {
	return filepath.Join(c.Dir, key+".json")
}

func lyricsCacheKey(q Query) string {
	if id := strings.TrimSpace(q.TrackID); id != "" {
		return sanitizeLyricsKey(id)
	}
	title := strings.TrimSpace(q.Title)
	artist := strings.TrimSpace(q.Artist)
	if title == "" || artist == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(strings.ToLower(artist) + "|" + strings.ToLower(title) + "|" + strconv.Itoa(q.DurationMs)))
	return "q_" + hex.EncodeToString(sum[:8])
}

func sanitizeLyricsKey(trackID string) string {
	var b strings.Builder
	for _, r := range trackID {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	s := b.String()
	if s == "" {
		return ""
	}
	if len(s) > 120 {
		s = s[:120]
	}
	return s
}
