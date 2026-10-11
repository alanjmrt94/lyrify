package config

import "testing"

func TestNormalize(t *testing.T) {
	o := normalize(Overlay{
		FontSize:     3,
		LyricOpacity: 2,
		BgOpacity:    -1,
		ShowTitle:    "nope",
		SizeMode:     "x",
	})
	if o.FontSize != 14 || o.LyricOpacity != 1 || o.BgOpacity != 0 {
		t.Fatalf("%+v", o)
	}
	if o.ShowTitle != ShowTitleHover || o.SizeMode != SizeAuto {
		t.Fatalf("%+v", o)
	}
}
