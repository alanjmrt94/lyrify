package spotify

import "fmt"

// Source identifies a playback backend.
type Source string

const (
	SourceAuto   Source = "auto"
	SourceMPRIS  Source = "mpris"
	SourceSMTC   Source = "smtc"
	SourceWebAPI Source = "webapi"
	SourceStub   Source = "stub"
)

// NewClient returns the best available client for the requested source.
// Priority when SourceAuto: platform default (MPRIS on Linux, SMTC on Windows),
// never Web API unless explicitly requested.
func NewClient(source Source) (Client, error) {
	if source == "" {
		source = SourceAuto
	}

	switch source {
	case SourceStub:
		return StubClient{}, nil
	case SourceWebAPI:
		return newWebAPIClient()
	case SourceMPRIS:
		return newMPRISClient()
	case SourceSMTC:
		return newSMTCClient()
	case SourceAuto:
		return newPlatformDefaultClient()
	default:
		return nil, fmt.Errorf("fuente de reproducción desconocida: %q", source)
	}
}
