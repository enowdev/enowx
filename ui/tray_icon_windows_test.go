package ui

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

// On Windows the tray shows the executable's artwork scaled to the notification area's
// size, and the generated logo when none is given.
func TestTrayIconIsTheScaledArtwork(t *testing.T) {
	var art bytes.Buffer
	if err := png.Encode(&art, image.NewNRGBA(image.Rect(0, 0, 512, 512))); err != nil {
		t.Fatal(err)
	}
	a := &App{opts: Options{TrayIcon: art.Bytes()}}
	img, err := png.Decode(bytes.NewReader(a.trayIcon([]byte("fallback"))))
	if err != nil || img.Bounds().Dx() != trayIconSize {
		t.Fatalf("scaled: %v %v", img, err)
	}
	if got := (&App{}).trayIcon([]byte("fallback")); string(got) != "fallback" {
		t.Errorf("no artwork: %q", got)
	}
}
