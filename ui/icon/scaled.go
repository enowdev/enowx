package icon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// Scaled is PNG data scaled down to size×size, each pixel the average of the source
// pixels it covers, weighted by their alpha; data itself when it isn't a PNG, is no
// larger than size, or isn't square. A 1024 px artwork in a 32 px slot is drawn by
// the system's own scaler otherwise, as it likes.
func Scaled(data []byte, size int) []byte {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return data
	}
	b := src.Bounds()
	if b.Dx() != b.Dy() || b.Dx() <= size || size <= 0 {
		return data
	}
	n := b.Dx()
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	for py := range size {
		for px := range size {
			x0, x1 := b.Min.X+px*n/size, b.Min.X+(px+1)*n/size
			y0, y1 := b.Min.Y+py*n/size, b.Min.Y+(py+1)*n/size
			var r, g, bl, a, count uint64
			for y := y0; y < max(y1, y0+1); y++ {
				for x := x0; x < max(x1, x0+1); x++ {
					pr, pg, pb, pa := src.At(x, y).RGBA() // premultiplied, 16 bits
					r, g, bl, a, count = r+uint64(pr), g+uint64(pg), bl+uint64(pb), a+uint64(pa), count+1
				}
			}
			if a == 0 {
				continue
			}
			// Back from premultiplied, 8 bits each.
			dst.SetNRGBA(px, py, color.NRGBA{
				R: uint8(r * 255 / a), G: uint8(g * 255 / a), B: uint8(bl * 255 / a),
				A: uint8(a / count >> 8),
			})
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return data
	}
	return out.Bytes()
}
