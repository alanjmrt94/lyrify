package lyrics

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Leading LRC timestamp tag(s). A line may repeat tags that share one lyric text:
//
//	[00:12.00][00:15.00]Hello
//
// Offset-only markers with no text (common on lrclib) are ignored:
//
//	[00:00.00][02:53.46]
var lrcTagRe = regexp.MustCompile(`^\[(\d{1,3}):(\d{2})(?:\.(\d{1,3}))?\]`)

// ParseLRC converts LRC text into timed lines. EndMs is inferred from the next start.
func ParseLRC(raw string) []Line {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	type pending struct {
		startMs int
		text    string
	}
	var items []pending

	for _, row := range strings.Split(raw, "\n") {
		row = strings.TrimSpace(row)
		if row == "" {
			continue
		}

		var starts []int
		rest := row
		for {
			m := lrcTagRe.FindStringSubmatch(rest)
			if m == nil {
				break
			}
			starts = append(starts, parseLRCClock(m[1], m[2], m[3]))
			rest = strings.TrimSpace(rest[len(m[0]):])
		}
		if len(starts) == 0 {
			continue
		}
		text := strings.TrimSpace(rest)
		if text == "" {
			// Empty after all tags: length/offset markers, not lyrics.
			continue
		}
		for _, startMs := range starts {
			items = append(items, pending{startMs: startMs, text: text})
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].startMs < items[j].startMs
	})

	out := make([]Line, 0, len(items))
	for i, item := range items {
		end := 0
		if i+1 < len(items) {
			end = items[i+1].startMs
		}
		out = append(out, Line{Text: item.text, StartMs: item.startMs, EndMs: end})
	}
	return out
}

func parseLRCClock(minStr, secStr, frac string) int {
	min, _ := strconv.Atoi(minStr)
	sec, _ := strconv.Atoi(secStr)
	ms := 0
	if frac != "" {
		// Normalize to milliseconds (1–3 digits).
		for len(frac) < 3 {
			frac += "0"
		}
		if len(frac) > 3 {
			frac = frac[:3]
		}
		ms, _ = strconv.Atoi(frac)
	}
	return min*60_000 + sec*1000 + ms
}

// StaticLines turns plain unsynced lyrics into lines with no useful timing
// (everything starts at 0; UI can show them as a block / scroll manually later).
func StaticLines(plain string) []Line {
	plain = strings.ReplaceAll(plain, "\r\n", "\n")
	plain = strings.ReplaceAll(plain, "\r", "\n")
	var out []Line
	for _, row := range strings.Split(plain, "\n") {
		row = strings.TrimSpace(row)
		if row == "" {
			continue
		}
		out = append(out, Line{Text: row, StartMs: 0, EndMs: 0})
	}
	return out
}
