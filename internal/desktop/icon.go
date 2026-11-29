package desktop

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// IconPNG is the tray and window icon: a gold F on a dark square.
func IconPNG() []byte {
	const n = 64
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	bg := color.NRGBA{R: 32, G: 28, B: 24, A: 255}
	gold := color.NRGBA{R: 212, G: 175, B: 55, A: 255}

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			img.SetNRGBA(x, y, bg)
		}
	}

	fill(img, gold, 16, 12, 26, 52)
	fill(img, gold, 16, 12, 48, 22)
	fill(img, gold, 16, 28, 40, 38)

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)

	return buf.Bytes()
}

func fill(img *image.NRGBA, c color.NRGBA, x0, y0, x1, y1 int) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
}
