package translate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
)

func TestNormalizeLang(t *testing.T) {
	if NormalizeLang("ES") != LangES {
		t.Fatal(NormalizeLang("ES"))
	}
	if NormalizeLang("original") != LangOriginal {
		t.Fatal(NormalizeLang("original"))
	}
}

func TestLikelyEnglish(t *testing.T) {
	if !LikelyEnglish([]string{"I love rock and roll", "So put another dime in the jukebox, baby"}) {
		t.Fatal("expected english")
	}
	if LikelyEnglish([]string{"Qué bonito es el amor", "También quiero más canciones"}) {
		t.Fatal("expected non-english")
	}
}

func TestWithTextsPreservesTiming(t *testing.T) {
	song := &lyrics.SongLyrics{
		TrackID: "t1",
		Source:  "lrclib",
		Synced:  true,
		Lines: []lyrics.Line{
			{Text: "Hello", StartMs: 1000, EndMs: 2000},
			{Text: "World", StartMs: 2000, EndMs: 0},
		},
	}
	out, err := WithTexts(song, []string{"Hola", "Mundo"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Lines[0].Text != "Hola" || out.Lines[0].StartMs != 1000 || out.Lines[0].EndMs != 2000 {
		t.Fatalf("%+v", out.Lines[0])
	}
	if out.Lines[1].Text != "Mundo" || out.Lines[1].StartMs != 2000 {
		t.Fatalf("%+v", out.Lines[1])
	}
}

func TestCacheRoundTrip(t *testing.T) {
	dir := t.TempDir()
	c := &Cache{Dir: dir}
	hash := "abc"
	if err := c.Put("track/1", hash, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	got, ok := c.Get("track/1", hash)
	if !ok || len(got) != 2 || got[0] != "a" {
		t.Fatalf("got=%v ok=%v", got, ok)
	}
	if _, ok := c.Get("track/1", "other"); ok {
		t.Fatal("expected miss on hash mismatch")
	}
	if _, err := os.Stat(filepath.Join(dir, "track_1.json")); err != nil {
		t.Fatal(err)
	}
}

func TestGoogleTranslatorBatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		qs := r.URL.Query()["q"]
		out := make([]string, len(qs))
		for i, q := range qs {
			out[i] = "ES:" + q
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	defer srv.Close()

	g := &GoogleTranslator{BaseURL: srv.URL, HTTPClient: srv.Client()}
	got, err := g.Translate(context.Background(), []string{"one", "two"}, "en", "es")
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != "ES:one" || got[1] != "ES:two" {
		t.Fatalf("%v", got)
	}
}
