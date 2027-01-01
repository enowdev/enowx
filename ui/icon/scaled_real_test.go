package icon

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

// The app's own artwork, 1024 px, comes out at the size asked with its corners clear
// and its middle drawn.
func TestScaledTheAppsArtwork(t *testing.T) {
	data, err := os.ReadFile("../../cmd/enowx/resources/icon.png")
	if err != nil {
		t.Skip(err)
	}
	img, err := png.Decode(bytes.NewReader(Scaled(data, 64)))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 64 || b.Dy() != 64 {
		t.Fatalf("size %v", b)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Errorf("the corner has alpha %d", a)
	}
	if _, _, _, a := img.At(32, 32).RGBA(); a == 0 {
		t.Error("the middle is clear")
	}
}
