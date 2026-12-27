package spotify

import "testing"

func TestFormatHRESULT(t *testing.T) {
	if got := formatHRESULT(0x80040154); got != "HRESULT 0x80040154" {
		t.Fatalf("got %s", got)
	}
}
