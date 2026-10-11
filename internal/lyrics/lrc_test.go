package lyrics

import (
	"strings"
	"testing"
)

func TestParseLRC(t *testing.T) {
	raw := `[00:17.12] I feel your breath upon my neck
[00:21.00] Second line
[01:02.5] Third
`
	lines := ParseLRC(raw)
	if len(lines) != 3 {
		t.Fatalf("got %d lines", len(lines))
	}
	if lines[0].StartMs != 17120 || lines[0].Text != "I feel your breath upon my neck" {
		t.Fatalf("%+v", lines[0])
	}
	if lines[0].EndMs != 21000 {
		t.Fatalf("end=%d", lines[0].EndMs)
	}
	if lines[2].StartMs != 62500 {
		t.Fatalf("start=%d", lines[2].StartMs)
	}
}

func TestParseLRCMultiTimestampAndEmptyMarkers(t *testing.T) {
	// lrclib often ends synced lyrics with offset-only multi-tags (no text).
	raw := `[00:15.33]I saw him dancin'
[00:20.45]I knew he must've been about 17
[00:12.00][00:22.00]Shared line
[00:00.00][01:35.62]
[00:00.00][02:53.46]
`
	lines := ParseLRC(raw)
	if len(lines) != 4 {
		t.Fatalf("got %d lines: %+v", len(lines), lines)
	}
	for _, line := range lines {
		if strings.HasPrefix(line.Text, "[") {
			t.Fatalf("timestamp leaked into text: %+v", line)
		}
	}
	// Sorted starts: 12s (shared), 15.33s, 20.45s, 22s (shared).
	wantStarts := []int{12000, 15330, 20450, 22000}
	wantTexts := []string{"Shared line", "I saw him dancin'", "I knew he must've been about 17", "Shared line"}
	for i := range wantStarts {
		if lines[i].StartMs != wantStarts[i] || lines[i].Text != wantTexts[i] {
			t.Fatalf("line %d = %+v; want start=%d text=%q", i, lines[i], wantStarts[i], wantTexts[i])
		}
	}
}

func TestStaticLines(t *testing.T) {
	lines := StaticLines("a\n\nb\n")
	if len(lines) != 2 || lines[0].Text != "a" || lines[1].Text != "b" {
		t.Fatalf("%+v", lines)
	}
}
