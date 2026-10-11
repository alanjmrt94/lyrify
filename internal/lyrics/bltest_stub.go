//go:build !lyrify_bltest

package lyrics

import "fmt"

// newBLTestProvider is a stub: the real private-host client is never committed.
// Copy bltest_live.go.example → bltest_live.go and build with -tags lyrify_bltest.
func newBLTestProvider() (Provider, error) {
	return nil, fmt.Errorf("bltest: no compilado — copiá bltest_live.go.example a bltest_live.go (gitignored) y usá: go run -tags lyrify_bltest ./cmd/lyrify --cli --lyrics=bltest")
}
