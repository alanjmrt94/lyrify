package lyrics

import (
	"context"
	"os"
	"testing"
)

type countingProvider struct {
	n    int
	song *SongLyrics
}

func (p *countingProvider) Name() string { return "count" }

func (p *countingProvider) Fetch(ctx context.Context, q Query) (*SongLyrics, error) {
	_ = ctx
	p.n++
	out := *p.song
	out.TrackID = q.TrackID
	return &out, nil
}

func TestDiskCacheRoundTrip(t *testing.T) {
	dir := t.TempDir()
	c, err := NewDiskCache(dir)
	if err != nil {
		t.Fatal(err)
	}
	q := Query{TrackID: "/com/spotify/track/abc", Title: "Song", Artist: "Artist"}
	song := &SongLyrics{
		TrackID: q.TrackID,
		Source:  "lrclib",
		Synced:  true,
		Lines:   []Line{{Text: "hola", StartMs: 0, EndMs: 1000}},
	}
	if err := c.Put(q, song); err != nil {
		t.Fatal(err)
	}
	got, ok := c.Get(q)
	if !ok || got.Lines[0].Text != "hola" || !got.Synced {
		t.Fatalf("got %+v ok=%v", got, ok)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("cache files=%d", len(entries))
	}
}

func TestCachedProviderHitsDisk(t *testing.T) {
	inner := &countingProvider{song: &SongLyrics{
		Source: "lrclib",
		Synced: true,
		Lines:  []Line{{Text: "line", StartMs: 0, EndMs: 500}},
	}}
	c, err := NewDiskCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &CachedProvider{Inner: inner, Cache: c}
	q := Query{TrackID: "tid1", Title: "T", Artist: "A", DurationMs: 1000}
	if _, err := p.Fetch(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Fetch(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if inner.n != 1 {
		t.Fatalf("inner calls=%d, want 1", inner.n)
	}
}

func TestLyricsCacheKeyNoPunctuationCollision(t *testing.T) {
	a := lyricsCacheKey(Query{TrackID: "a|b"})
	b := lyricsCacheKey(Query{TrackID: "a_b"})
	if a == "" || b == "" || a == b {
		t.Fatalf("keys collided: %q %q", a, b)
	}
}

func TestLyricsCacheKeyFallback(t *testing.T) {
	a := lyricsCacheKey(Query{Title: "Song", Artist: "Artist", DurationMs: 1200})
	b := lyricsCacheKey(Query{Title: "song", Artist: "artist", DurationMs: 1200})
	if a == "" || a != b {
		t.Fatalf("fallback keys %q %q", a, b)
	}
	if lyricsCacheKey(Query{}) != "" {
		t.Fatal("empty query should not cache")
	}
}
