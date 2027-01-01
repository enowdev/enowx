package icon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func squarePNG(t *testing.T, n int, fill func(x, y int) color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			img.SetNRGBA(x, y, fill(x, y))
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Artwork is scaled down to the size asked, its edges blended by coverage and its
// color kept where it is partly see-through; what can't be scaled comes back as it was.
func TestScaled(t *testing.T) {
	white := color.NRGBA{255, 255, 255, 255}
	// Left half white, right half clear: a pixel over the middle is half covered.
	half := squarePNG(t, 8, func(x, y int) color.NRGBA {
		if x < 4 {
			return white
		}
		return color.NRGBA{}
	})
	got, err := png.Decode(bytes.NewReader(Scaled(half, 2)))
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds().Dx() != 2 || got.Bounds().Dy() != 2 {
		t.Fatalf("size %v", got.Bounds())
	}
	if c := color.NRGBAModel.Convert(got.At(0, 0)).(color.NRGBA); c != white {
		t.Errorf("a covered pixel: %+v", c)
	}
	if _, _, _, a := got.At(1, 1).RGBA(); a != 0 {
		t.Errorf("an uncovered pixel has alpha %d", a)
	}
	// A pixel half white, half clear keeps its color and half its alpha.
	mixed := squarePNG(t, 4, func(x, y int) color.NRGBA {
		if x%2 == 0 {
			return white
		}
		return color.NRGBA{}
	})
	m, _ := png.Decode(bytes.NewReader(Scaled(mixed, 2)))
	if c := color.NRGBAModel.Convert(m.At(0, 0)).(color.NRGBA); c.R < 250 || c.G < 250 || c.B < 250 || c.A < 120 || c.A > 135 {
		t.Errorf("a half-covered pixel: %+v", c)
	}

	for name, data := range map[string][]byte{
		"not a PNG":     []byte("nope"),
		"already small": squarePNG(t, 16, func(int, int) color.NRGBA { return white }),
	} {
		if out := Scaled(data, 32); !bytes.Equal(out, data) {
			t.Errorf("%s changed", name)
		}
	}
	wide := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	var b bytes.Buffer
	_ = png.Encode(&b, wide)
	if !bytes.Equal(Scaled(b.Bytes(), 16), b.Bytes()) {
		t.Error("a picture not square changed")
	}
}
