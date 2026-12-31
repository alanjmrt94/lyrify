package overlay

import "testing"

func TestErrAlreadyRunning(t *testing.T) {
	if ErrAlreadyRunning == nil || ErrAlreadyRunning.Error() == "" {
		t.Fatal("ErrAlreadyRunning vacío")
	}
}
