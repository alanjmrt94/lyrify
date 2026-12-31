package cli

import "testing"

func TestFormatMs(t *testing.T) {
	cases := map[int]string{
		-5:    "0:00",
		0:     "0:00",
		999:   "0:00",
		1000:  "0:01",
		61000: "1:01",
	}
	for in, want := range cases {
		if got := formatMs(in); got != want {
			t.Fatalf("%d → %q, want %q", in, got, want)
		}
	}
}
