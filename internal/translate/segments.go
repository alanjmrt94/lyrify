package translate

import (
	"context"
	"strings"
	"unicode"
)

type scriptRun struct {
	text string
	cjk  bool
}

// SplitScriptRuns splits a line into CJK vs non-CJK runs (keeps punctuation with neighbors).
func SplitScriptRuns(line string) []scriptRun {
	if line == "" {
		return nil
	}
	var runs []scriptRun
	var b strings.Builder
	var curCJK *bool
	flush := func(isCJK bool) {
		if b.Len() == 0 {
			return
		}
		runs = append(runs, scriptRun{text: b.String(), cjk: isCJK})
		b.Reset()
	}
	for _, r := range line {
		isCJK := unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r)
		// Spaces/punct stick to the current run.
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			b.WriteRune(r)
			continue
		}
		if curCJK == nil {
			v := isCJK
			curCJK = &v
			b.WriteRune(r)
			continue
		}
		if isCJK != *curCJK {
			flush(*curCJK)
			v := isCJK
			curCJK = &v
		}
		b.WriteRune(r)
	}
	if curCJK != nil {
		flush(*curCJK)
	} else if b.Len() > 0 {
		runs = append(runs, scriptRun{text: b.String(), cjk: false})
	}
	return runs
}

// TranslateLinesTo translates each line to targetLang.
// Lines with mixed CJK+Latin are split so CJK uses zh-CN and the rest uses auto
// (cubre italiano/francés/alemán embebidos en inglés).
func TranslateLinesTo(ctx context.Context, tr Translator, lines []string, targetLang string) ([]string, error) {
	if tr == nil {
		return nil, nil
	}
	target := GoogleCode(targetLang)
	if target == "auto" {
		target = "es"
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			out[i] = line
			continue
		}
		translated, err := translateOneMixed(ctx, tr, line, target)
		if err != nil {
			return nil, err
		}
		out[i] = translated
	}
	return out, nil
}

func translateOneMixed(ctx context.Context, tr Translator, line, target string) (string, error) {
	runs := SplitScriptRuns(line)
	if len(runs) <= 1 {
		res, err := tr.Translate(ctx, []string{line}, "auto", target)
		if err != nil {
			return "", err
		}
		if len(res) == 0 {
			return line, nil
		}
		return res[0], nil
	}
	var b strings.Builder
	for _, run := range runs {
		text := run.text
		if strings.TrimSpace(text) == "" {
			b.WriteString(text)
			continue
		}
		sl := "auto"
		if run.cjk {
			sl = "zh-CN"
		}
		res, err := tr.Translate(ctx, []string{text}, sl, target)
		if err != nil {
			return "", err
		}
		if len(res) > 0 && strings.TrimSpace(res[0]) != "" {
			b.WriteString(res[0])
		} else {
			b.WriteString(text)
		}
	}
	return b.String(), nil
}
