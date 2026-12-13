package pet

import "image"

// HitMask is the clickable silhouette of every pose together.
// A window region built from one frame, such as idle, cuts off raised paws
// and the mouse arm. dilate grows the mask by that many pixels so a 1–2px
// breathing bob still lands inside the region.
func HitMask(frames []*image.NRGBA, thresh uint8, dilate int) []byte {
	var w, h int
	for _, img := range frames {
		if img == nil {
			continue
		}
		w, h = img.Bounds().Dx(), img.Bounds().Dy()
		break
	}
	if w == 0 || h == 0 {
		return nil
	}
	mask := make([]byte, w*h)
	for _, img := range frames {
		if img == nil || img.Bounds().Dx() != w || img.Bounds().Dy() != h {
			continue
		}
		pix := img.Pix
		for i := 0; i < w*h; i++ {
			if pix[i*4+3] >= thresh {
				mask[i] = 1
			}
		}
	}
	if dilate <= 0 {
		return mask
	}
	grown := make([]byte, len(mask))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if mask[y*w+x] == 0 {
				continue
			}
			y0, y1 := y-dilate, y+dilate
			x0, x1 := x-dilate, x+dilate
			if y0 < 0 {
				y0 = 0
			}
			if x0 < 0 {
				x0 = 0
			}
			if y1 >= h {
				y1 = h - 1
			}
			if x1 >= w {
				x1 = w - 1
			}
			for yy := y0; yy <= y1; yy++ {
				row := yy * w
				for xx := x0; xx <= x1; xx++ {
					grown[row+xx] = 1
				}
			}
		}
	}
	return grown
}

// HitFrames returns every cached pose, morning and evening, at the current scale.
// The window hit region is the union of these, not whichever pose is on screen.
func (r *Renderer) HitFrames() []*image.NRGBA {
	r.ensureFrames()
	names := []string{FrameIdle, FrameLeft, FrameRight, FrameMouse, FrameBlink}
	out := make([]*image.NRGBA, 0, len(names)*2)
	for _, name := range names {
		if img := r.day[name]; img != nil {
			out = append(out, img)
		}
		if r.night != nil {
			if img := r.night[name]; img != nil {
				out = append(out, img)
			}
		}
	}
	return out
}
