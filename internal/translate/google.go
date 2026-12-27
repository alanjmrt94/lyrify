package translate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/alanjmrt94/lyrify/internal/version"
)

const (
	googleTranslateURL = "https://clients5.google.com/translate_a/t"
	// Keep each GET well under typical URL limits.
	maxBatchRunes = 1400
)

func googleUA() string {
	v := version.Version
	if v == "" {
		v = "dev"
	}
	return "Lyrify v" + v + " (" + version.GitHubURL + ")"
}

// GoogleTranslator uses the public Chrome dictionary translate endpoint (no API key).
type GoogleTranslator struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewGoogleTranslator builds a translator with a short timeout.
func NewGoogleTranslator() *GoogleTranslator {
	return &GoogleTranslator{
		BaseURL: googleTranslateURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// Translate converts texts from sourceLang to targetLang (same order/length).
func (g *GoogleTranslator) Translate(ctx context.Context, texts []string, sourceLang, targetLang string) ([]string, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	sourceLang = strings.TrimSpace(sourceLang)
	targetLang = strings.TrimSpace(targetLang)
	if sourceLang == "" {
		sourceLang = "en"
	}
	if targetLang == "" {
		targetLang = "es"
	}

	out := make([]string, len(texts))
	for start := 0; start < len(texts); {
		end := nextBatchEnd(texts, start, maxBatchRunes)
		batch := texts[start:end]
		translated, err := g.translateBatch(ctx, batch, sourceLang, targetLang)
		if err != nil {
			return nil, err
		}
		if len(translated) != len(batch) {
			return nil, fmt.Errorf("google translate: %d respuestas para %d líneas", len(translated), len(batch))
		}
		copy(out[start:end], translated)
		start = end
	}
	return out, nil
}

func nextBatchEnd(texts []string, start, maxRunes int) int {
	total := 0
	end := start
	for end < len(texts) {
		n := len([]rune(texts[end])) + 8
		if end > start && total+n > maxRunes {
			break
		}
		total += n
		end++
		if end == start+1 && total > maxRunes {
			// Single oversized line: still send alone.
			break
		}
	}
	if end == start {
		return start + 1
	}
	return end
}

func (g *GoogleTranslator) translateBatch(ctx context.Context, texts []string, sourceLang, targetLang string) ([]string, error) {
	base := g.BaseURL
	if base == "" {
		base = googleTranslateURL
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	vals := url.Values{}
	vals.Set("client", "dict-chrome-ex")
	vals.Set("sl", sourceLang)
	vals.Set("tl", targetLang)
	for _, t := range texts {
		vals.Add("q", t)
	}
	u.RawQuery = vals.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", googleUA())
	req.Header.Set("Accept", "application/json")

	client := g.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google translate: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google translate: status %d", res.StatusCode)
	}
	return parseGoogleTranslateResponse(body, len(texts))
}

func parseGoogleTranslateResponse(body []byte, expect int) ([]string, error) {
	var arr []any
	if err := json.Unmarshal(body, &arr); err != nil {
		return nil, fmt.Errorf("google translate: json: %w", err)
	}
	if len(arr) == 0 {
		return nil, fmt.Errorf("google translate: respuesta vacía")
	}

	// Multi-q: ["a","b"] or nested [["a","en"],["b","en"]] (older shapes).
	if len(arr) == expect {
		out := make([]string, 0, expect)
		for _, item := range arr {
			s, ok := flattenTranslateItem(item)
			if !ok {
				return nil, fmt.Errorf("google translate: ítem inesperado %T", item)
			}
			out = append(out, s)
		}
		return out, nil
	}

	// Single-q with newlines joined: ["line1\nline2"]
	if expect > 1 && len(arr) == 1 {
		s, ok := flattenTranslateItem(arr[0])
		if !ok {
			return nil, fmt.Errorf("google translate: forma inesperada")
		}
		parts := strings.Split(s, "\n")
		if len(parts) == expect {
			return parts, nil
		}
	}

	return nil, fmt.Errorf("google translate: %d ítems, se esperaban %d", len(arr), expect)
}

func flattenTranslateItem(v any) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case []any:
		if len(t) == 0 {
			return "", false
		}
		if s, ok := t[0].(string); ok {
			return s, true
		}
	}
	return "", false
}
