package translate

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Cache stores per-track translated line texts on disk.
type Cache struct {
	Dir string
}

type cacheFile struct {
	TrackID string   `json:"trackId"`
	Hash    string   `json:"hash"`
	Source  string   `json:"source"`
	Target  string   `json:"target"`
	Lines   []string `json:"lines"`
}

// DefaultCacheDir returns ~/.cache/lyrify/translations (or OS equivalent).
func DefaultCacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "lyrify", "translations"), nil
}

// NewCache uses dir, or the default cache directory when empty.
func NewCache(dir string) (*Cache, error) {
	if strings.TrimSpace(dir) == "" {
		var err error
		dir, err = DefaultCacheDir()
		if err != nil {
			return nil, err
		}
	}
	return &Cache{Dir: dir}, nil
}

// Get returns cached lines when trackID+hash+target match.
func (c *Cache) Get(trackID, hash, target string) ([]string, bool) {
	if c == nil || trackID == "" || hash == "" {
		return nil, false
	}
	target = NormalizeLang(target)
	data, err := os.ReadFile(c.pathFor(trackID, target))
	if err != nil {
		return nil, false
	}
	var doc cacheFile
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, false
	}
	if doc.Hash != hash || NormalizeLang(doc.Target) != target || len(doc.Lines) == 0 {
		return nil, false
	}
	out := make([]string, len(doc.Lines))
	copy(out, doc.Lines)
	return out, true
}

// Put writes translated lines for a track fingerprint and target language.
func (c *Cache) Put(trackID, hash, target string, lines []string) error {
	if c == nil {
		return errors.New("cache nula")
	}
	if trackID == "" || hash == "" {
		return errors.New("track o hash vacío")
	}
	target = NormalizeLang(target)
	if err := os.MkdirAll(c.Dir, 0o755); err != nil {
		return err
	}
	doc := cacheFile{
		TrackID: trackID,
		Hash:    hash,
		Source:  "auto",
		Target:  target,
		Lines:   lines,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	path := c.pathFor(trackID, target)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (c *Cache) pathFor(trackID, target string) string {
	safe := sanitizeTrackKey(trackID)
	tgt := sanitizeTrackKey(NormalizeLang(target))
	return filepath.Join(c.Dir, safe+"_"+tgt+".json")
}

func sanitizeTrackKey(trackID string) string {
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
		return "unknown"
	}
	if len(s) > 120 {
		s = s[:120]
	}
	return s
}
