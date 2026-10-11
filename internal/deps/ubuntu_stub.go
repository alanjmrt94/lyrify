//go:build !linux

package deps

// Finding is unused on non-Linux.
type Finding struct {
	ID       string
	Critical bool
	Package  string
	Message  string
}

// CheckUbuntu is a no-op outside Linux.
func CheckUbuntu() []Finding { return nil }

// AptInstallHint is a no-op outside Linux.
func AptInstallHint(findings []Finding) string { return "" }

// SummaryText is a no-op outside Linux.
func SummaryText(findings []Finding) string { return "" }
