//go:build !windows

package wintray

// Start is a no-op outside Windows.
func Start(h Handler) func() {
	_ = h
	return func() {}
}
