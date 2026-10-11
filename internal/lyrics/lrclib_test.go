package lyrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLRCLIBGetSynced(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/get" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Fatal("missing User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": 1,
			"trackName": "I Want to Live",
			"artistName": "Borislav Slavov",
			"duration": 233,
			"instrumental": false,
			"syncedLyrics": "[00:17.12] line one\n[00:21.00] line two\n",
			"plainLyrics": null
		}`))
	}))
	defer srv.Close()

	p := NewLRCLIBProvider()
	p.BaseURL = srv.URL
	song, err := p.Fetch(context.Background(), Query{
		TrackID:    "abc",
		Title:      "I Want to Live",
		Artist:     "Borislav Slavov",
		DurationMs: 233_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !song.Synced || len(song.Lines) != 2 || song.Lines[0].Text != "line one" {
		t.Fatalf("%+v", song)
	}
}

func TestLRCLIBNotFoundThenSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/get":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"statusCode":404,"name":"TrackNotFound","message":"x"}`))
		case "/api/search":
			_, _ = w.Write([]byte(`[{
				"id": 2,
				"trackName": "Song",
				"artistName": "Artist",
				"duration": 180,
				"syncedLyrics": "[00:01.00] hello\n",
				"plainLyrics": null
			}]`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	p := NewLRCLIBProvider()
	p.BaseURL = srv.URL
	song, err := p.Fetch(context.Background(), Query{Title: "Song", Artist: "Artist", DurationMs: 180_000})
	if err != nil {
		t.Fatal(err)
	}
	if len(song.Lines) != 1 || song.Lines[0].Text != "hello" {
		t.Fatalf("%+v", song)
	}
}
