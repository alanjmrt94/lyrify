package translate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/alanjmrt94/lyrify/internal/fsutil"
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
	if err := os.MkdirAll(c.Dir, 0o700); err != nil {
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
	return fsutil.WriteFileAtomic(c.pathFor(trackID, target), data, 0o600)
}

func (c *Cache) pathFor(trackID, target string) string {
	safe := sanitizeTrackKey(trackID)
	tgt := sanitizeTrackKey(NormalizeLang(target))
	return filepath.Join(c.Dir, safe+"_"+tgt+".json")
}

func sanitizeTrackKey(trackID string) string {
	if strings.TrimSpace(trackID) == "" {
		return "unknown"
	}
	sum := sha256.Sum256([]byte(trackID))
	return hex.EncodeToString(sum[:16])
}
