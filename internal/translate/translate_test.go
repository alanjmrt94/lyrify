package translate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
)

func TestNormalizeLang(t *testing.T) {
	if NormalizeLang("ES") != LangES {
		t.Fatal(NormalizeLang("ES"))
	}
	if NormalizeLang("zh-CN") != LangZH {
		t.Fatal(NormalizeLang("zh-CN"))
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

func TestSplitScriptRuns(t *testing.T) {
	runs := SplitScriptRuns("Hello 你好 world")
	if len(runs) < 2 {
		t.Fatalf("runs=%+v", runs)
	}
	var hasCJK, hasLatin bool
	for _, r := range runs {
		if r.cjk {
			hasCJK = true
		} else if stringsTrim(r.text) != "" {
			hasLatin = true
		}
	}
	if !hasCJK || !hasLatin {
		t.Fatalf("expected mixed runs: %+v", runs)
	}
}

func stringsTrim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	return s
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
	out, err := WithTexts(song, []string{"Hola", "Mundo"}, LangES)
	if err != nil {
		t.Fatal(err)
	}
	if out.Lines[0].Text != "Hola" || out.Lines[0].StartMs != 1000 || out.Lines[0].EndMs != 2000 {
		t.Fatalf("%+v", out.Lines[0])
	}
}

func TestCacheRoundTrip(t *testing.T) {
	dir := t.TempDir()
	c := &Cache{Dir: dir}
	hash := "abc"
	if err := c.Put("track/1", hash, LangES, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	got, ok := c.Get("track/1", hash, LangES)
	if !ok || len(got) != 2 || got[0] != "a" {
		t.Fatalf("got=%v ok=%v", got, ok)
	}
	if _, ok := c.Get("track/1", hash, LangFR); ok {
		t.Fatal("expected miss on target mismatch")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("cache files=%d", len(entries))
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
