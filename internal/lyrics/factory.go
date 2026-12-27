package lyrics

import (
	"fmt"
	"os"
	"strings"
)

// Source identifies a lyrics backend.
type Source string

const (
	SourceAuto   Source = "auto"
	SourceLRCLIB Source = "lrclib"
	SourceStub   Source = "stub"
	// SourceBLTest is a local-only test switch. Requires building with
	// -tags lyrify_bltest and a gitignored bltest_live.go (see *.example).
	SourceBLTest Source = "bltest"
)

// NewProvider returns the lyrics provider for the requested source.
// Default (auto) is LRCLIB — the supported open alternative.
func NewProvider(source Source) (Provider, error) {
	if source == "" {
		source = SourceAuto
	}
	source = Source(strings.ToLower(string(source)))

	switch source {
	case SourceAuto, SourceLRCLIB:
		return WrapDiskCache(NewLRCLIBProvider()), nil
	case SourceStub:
		return StubProvider{}, nil
	case SourceBLTest:
		if os.Getenv("LYRIFY_BL_TEST") != "1" {
			return nil, fmt.Errorf("bltest: definí LYRIFY_BL_TEST=1 y compilá con -tags lyrify_bltest (solo local; ver bltest_live.go.example)")
		}
		return newBLTestProvider()
	default:
		return nil, fmt.Errorf("proveedor de letras desconocido: %q", source)
	}
}
