package gfx

import (
	"image"

	xdraw "golang.org/x/image/draw"
)

// ScaleNRGBA resamples src to w×h with Catmull-Rom filtering so small
// wheel sizes stay sharp instead of turning into a blur.
func ScaleNRGBA(src *image.NRGBA, w, h int) *image.NRGBA {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	sb := src.Bounds()
	if sb.Dx() == w && sb.Dy() == h {
		return src
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, sb, xdraw.Over, nil)
	return dst
}
