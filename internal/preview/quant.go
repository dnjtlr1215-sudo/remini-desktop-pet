package preview

import (
	"image"
	"image/color"
	"sort"
)

type rgb struct{ r, g, b uint8 }

// quantize builds a palette with median cut over the colors actually used.
func quantize(frames []*image.NRGBA, max int) []color.Color {
	counts := map[rgb]int{}
	for _, fr := range frames {
		pix := fr.Pix
		// Sample every other pixel; the palette is shared and flat colors dominate.
		for i := 0; i < len(pix); i += 8 {
			counts[rgb{pix[i], pix[i+1], pix[i+2]}]++
		}
	}
	type box struct {
		cols []rgb
		n    int
	}
	all := make([]rgb, 0, len(counts))
	for c := range counts {
		all = append(all, c)
	}
	var split func(cols []rgb, budget int) []rgb
	split = func(cols []rgb, budget int) []rgb {
		if len(cols) == 0 {
			return nil
		}
		if budget <= 1 || len(cols) == 1 {
			return []rgb{average(cols, counts)}
		}
		ch, lo, hi := channelRange(cols)
		if hi == lo {
			return []rgb{average(cols, counts)}
		}
		sort.Slice(cols, func(i, j int) bool { return channel(cols[i], ch) < channel(cols[j], ch) })
		// Weight-aware midpoint.
		total := 0
		for _, c := range cols {
			total += counts[c]
		}
		half, acc, mid := total/2, 0, len(cols)/2
		for i, c := range cols {
			acc += counts[c]
			if acc >= half {
				mid = i + 1
				break
			}
		}
		if mid < 1 {
			mid = 1
		}
		if mid >= len(cols) {
			mid = len(cols) - 1
		}
		leftN := budget / 2
		rightN := budget - leftN
		out := split(append([]rgb(nil), cols[:mid]...), leftN)
		out = append(out, split(append([]rgb(nil), cols[mid:]...), rightN)...)
		return out
	}
	chosen := split(all, max)
	pal := make([]color.Color, len(chosen))
	for i, c := range chosen {
		pal[i] = color.RGBA{R: c.r, G: c.g, B: c.b, A: 255}
	}
	return pal
}

func palettize(fr *image.NRGBA, pal []color.Color) *image.Paletted {
	b := fr.Bounds()
	dst := image.NewPaletted(b, pal)
	// Map 5-bit buckets once so each pixel is a table lookup.
	const bits = 5
	const n = 1 << bits
	table := make([]uint8, n*n*n)
	for i := range table {
		r := uint8((i/(n*n)<<(8-bits) + (1 << (7 - bits))))
		g := uint8(((i/n)%n)<<(8-bits) + (1 << (7 - bits)))
		bl := uint8((i%n)<<(8-bits) + (1 << (7 - bits)))
		table[i] = nearest(pal, r, g, bl)
	}
	pix := fr.Pix
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			i := (y*b.Dx() + x) * 4
			key := int(pix[i]>>(8-bits))*n*n + int(pix[i+1]>>(8-bits))*n + int(pix[i+2]>>(8-bits))
			dst.SetColorIndex(x, y, table[key])
		}
	}
	return dst
}

func nearest(pal []color.Color, r, g, b uint8) uint8 {
	best, bestD := 0, 1<<30
	for i, c := range pal {
		cr, cg, cb, _ := c.RGBA()
		dr := int(r) - int(cr>>8)
		dg := int(g) - int(cg>>8)
		db := int(b) - int(cb>>8)
		d := dr*dr + dg*dg + db*db
		if d < bestD {
			bestD = d
			best = i
		}
	}
	return uint8(best)
}

func average(cols []rgb, counts map[rgb]int) rgb {
	if len(cols) == 0 {
		return rgb{}
	}
	var rs, gs, bs, n int
	for _, c := range cols {
		w := counts[c]
		if w < 1 {
			w = 1
		}
		rs += int(c.r) * w
		gs += int(c.g) * w
		bs += int(c.b) * w
		n += w
	}
	return rgb{uint8(rs / n), uint8(gs / n), uint8(bs / n)}
}

func channel(c rgb, ch int) uint8 {
	switch ch {
	case 0:
		return c.r
	case 1:
		return c.g
	default:
		return c.b
	}
}

func channelRange(cols []rgb) (ch int, lo, hi uint8) {
	best := -1
	for k := 0; k < 3; k++ {
		l, h := channel(cols[0], k), channel(cols[0], k)
		for _, c := range cols[1:] {
			v := channel(c, k)
			if v < l {
				l = v
			}
			if v > h {
				h = v
			}
		}
		span := int(h) - int(l)
		if span > best {
			best = span
			ch, lo, hi = k, l, h
		}
	}
	return ch, lo, hi
}
