package spotify

import "fmt"

// formatHRESULT arma el código WinRT en hex, sin depender de FormatMessage.
func formatHRESULT(code uint32) string {
	return fmt.Sprintf("HRESULT 0x%08X", code)
}
