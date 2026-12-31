package window

import "testing"

func TestAvailableMatchesBuild(t *testing.T) {
	_ = Options{LyricsLanguage: "es", OpenSettings: true}
	if Available() {
		return
	}
	if err := Run(nil, nil, Options{}); err == nil {
		t.Fatal("sin tag wails, Run debe fallar")
	}
}
