package spotify

import (
	"fmt"
	"strings"
)

// mprisRaw holds already-decoded MPRIS fields (no D-Bus types) for mapping/tests.
type mprisRaw struct {
	Title      string
	Artists    []string
	Album      string
	TrackID    string
	LengthUs   int64
	PositionUs int64
	Status     string
}

func playbackFromMPRIS(raw mprisRaw) (*PlaybackState, error) {
	title := strings.TrimSpace(raw.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: metadata sin título", ErrUnavailable)
	}

	artist := strings.Join(nonEmpty(raw.Artists), ", ")
	trackID := normalizeTrackID(raw.TrackID)
	if trackID == "" {
		trackID = title + "|" + artist
	}

	progressMs := int(raw.PositionUs / 1000)
	if progressMs < 0 {
		progressMs = 0
	}
	durationMs := int(raw.LengthUs / 1000)
	if durationMs < 0 {
		durationMs = 0
	}

	return &PlaybackState{
		TrackID:    trackID,
		Title:      title,
		Artist:     artist,
		Album:      strings.TrimSpace(raw.Album),
		DurationMs: durationMs,
		ProgressMs: progressMs,
		IsPlaying:  strings.EqualFold(raw.Status, "Playing"),
	}, nil
}

func normalizeTrackID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	// Spotify MPRIS trackid looks like /com/spotify/track/<id>
	if i := strings.LastIndex(id, "/"); i >= 0 && i+1 < len(id) {
		return id[i+1:]
	}
	return id
}

func nonEmpty(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

// variantString extracts a string from a loosely typed metadata value.
func variantString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	default:
		return fmt.Sprint(t)
	}
}

// variantStrings extracts a string slice (xesam:artist).
func variantStrings(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	case string:
		return []string{t}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, variantString(item))
		}
		return out
	default:
		s := strings.TrimSpace(fmt.Sprint(t))
		if s == "" || s == "<nil>" {
			return nil
		}
		return []string{s}
	}
}

// variantInt64 extracts int64 (position / length in µs).
func variantInt64(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int32:
		return int64(t)
	case int:
		return int64(t)
	case uint64:
		return int64(t)
	case uint32:
		return int64(t)
	default:
		return 0
	}
}
