// Package gfx is a small anti-aliased software rasterizer.
// Shapes are drawn with signed-distance coverage so layered sprites stay crisp.
package gfx

import (
	"image"
	"image/color"
	"math"
)

// Canvas is a straight-alpha NRGBA buffer.
type Canvas struct {
	*image.NRGBA
}

// New returns a transparent canvas.
func New(w, h int) *Canvas {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return &Canvas{NRGBA: image.NewNRGBA(image.Rect(0, 0, w, h))}
}

// W is the canvas width.
func (c *Canvas) W() int { return c.Bounds().Dx() }

// H is the canvas height.
func (c *Canvas) H() int { return c.Bounds().Dy() }

// Clear zeroes every pixel.
func (c *Canvas) Clear() {
	clear(c.Pix)
}

// Sprite is a tightly cropped image plus its origin on the design canvas.
type Sprite struct {
	Img  *image.NRGBA
	X, Y int
}

// Crop packs opaque pixels into a smaller sprite. Empty canvases yield a 1×1 sprite.
func Crop(src *image.NRGBA) *Sprite {
	b := src.Bounds()
	minX, minY := b.Max.X, b.Max.Y
	maxX, maxY := b.Min.X-1, b.Min.Y-1
	w := b.Dx()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := (y - b.Min.Y) * w
		for x := b.Min.X; x < b.Max.X; x++ {
			if src.Pix[(row+x-b.Min.X)*4+3] == 0 {
				continue
			}
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if maxX < minX || maxY < minY {
		return &Sprite{Img: image.NewNRGBA(image.Rect(0, 0, 1, 1))}
	}
	dw, dh := maxX-minX+1, maxY-minY+1
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		copy(dst.Pix[y*dw*4:(y+1)*dw*4], src.Pix[((minY-b.Min.Y+y)*w+(minX-b.Min.X))*4:((minY-b.Min.Y+y)*w+(minX-b.Min.X)+dw)*4])
	}
	return &Sprite{Img: dst, X: minX, Y: minY}
}

// Blit copies src onto c at (dx, dy) with a straight-alpha multiplier in 0..1.
func (c *Canvas) Blit(src *image.NRGBA, dx, dy int, alpha float64) {
	if src == nil || alpha <= 0 {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	for y := 0; y < sh; y++ {
		dyy := dy + y
		if dyy < 0 || dyy >= c.H() {
			continue
		}
		for x := 0; x < sw; x++ {
			dxx := dx + x
			if dxx < 0 || dxx >= c.W() {
				continue
			}
			i := (y*sw + x) * 4
			sa := int(float64(src.Pix[i+3]) * alpha)
			if sa <= 0 {
				continue
			}
			c.blendAt(dxx, dyy, int(src.Pix[i]), int(src.Pix[i+1]), int(src.Pix[i+2]), sa)
		}
	}
}

// BlitSprite draws a cropped sprite with an extra integer offset.
func (c *Canvas) BlitSprite(s *Sprite, dx, dy int) {
	if s == nil || s.Img == nil {
		return
	}
	c.Blit(s.Img, s.X+dx, s.Y+dy, 1)
}

// FillEllipse fills an axis-aligned ellipse.
func (c *Canvas) FillEllipse(cx, cy, rx, ry float64, col color.NRGBA) {
	if rx <= 0.2 || ry <= 0.2 || col.A == 0 {
		return
	}
	c.fillEllipse(cx, cy, rx, ry, 0, col)
}

// FillEllipseRot fills an ellipse rotated by ang radians.
func (c *Canvas) FillEllipseRot(cx, cy, rx, ry, ang float64, col color.NRGBA) {
	if rx <= 0.2 || ry <= 0.2 || col.A == 0 {
		return
	}
	c.fillEllipse(cx, cy, rx, ry, ang, col)
}

func (c *Canvas) fillEllipse(cx, cy, rx, ry, ang float64, col color.NRGBA) {
	cos, sin := 1.0, 0.0
	if ang != 0 {
		cos, sin = math.Cos(ang), math.Sin(ang)
	}
	extent := math.Hypot(rx, ry) + 1.5
	minX := int(math.Floor(cx - extent))
	maxX := int(math.Ceil(cx + extent))
	minY := int(math.Floor(cy - extent))
	maxY := int(math.Ceil(cy + extent))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= c.W() {
		maxX = c.W() - 1
	}
	if maxY >= c.H() {
		maxY = c.H() - 1
	}
	cr, cg, cb, ca := int(col.R), int(col.G), int(col.B), int(col.A)
	for y := minY; y <= maxY; y++ {
		py := float64(y) + 0.5
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			dx0, dy0 := px-cx, py-cy
			lx := dx0*cos + dy0*sin
			ly := -dx0*sin + dy0*cos
			nx := lx / rx
			ny := ly / ry
			d := math.Hypot(nx, ny)
			var sd float64
			if d < 1e-6 {
				sd = -math.Min(rx, ry)
			} else {
				gx := (nx / d) / rx
				gy := (ny / d) / ry
				sd = (d - 1) / math.Hypot(gx, gy)
			}
			if sd >= 1 {
				continue
			}
			cover := 1.0
			if sd > -1 {
				cover = clamp(0.5-sd, 0, 1)
			}
			if cover <= 0 {
				continue
			}
			c.blendAt(x, y, cr, cg, cb, int(float64(ca)*cover+0.5))
		}
	}
}

// FillRoundRect fills a rounded rectangle given by its top-left corner.
func (c *Canvas) FillRoundRect(x, y, w, h, rad float64, col color.NRGBA) {
	if w <= 0 || h <= 0 || col.A == 0 {
		return
	}
	cx := x + w/2
	cy := y + h/2
	hw := w / 2
	hh := h / 2
	r := rad
	if r > hw {
		r = hw
	}
	if r > hh {
		r = hh
	}
	if r < 0 {
		r = 0
	}
	minX := int(math.Floor(x)) - 1
	minY := int(math.Floor(y)) - 1
	maxX := int(math.Ceil(x+w)) + 1
	maxY := int(math.Ceil(y+h)) + 1
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= c.W() {
		maxX = c.W() - 1
	}
	if maxY >= c.H() {
		maxY = c.H() - 1
	}
	cr, cg, cb, ca := int(col.R), int(col.G), int(col.B), int(col.A)
	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			qx := math.Abs(fx-cx) - (hw - r)
			qy := math.Abs(fy-cy) - (hh - r)
			ox := math.Max(qx, 0)
			oy := math.Max(qy, 0)
			sd := math.Hypot(ox, oy) + math.Min(math.Max(qx, qy), 0) - r
			if sd >= 1 {
				continue
			}
			cover := 1.0
			if sd > -1 {
				cover = clamp(0.5-sd, 0, 1)
			}
			if cover <= 0 {
				continue
			}
			c.blendAt(px, py, cr, cg, cb, int(float64(ca)*cover+0.5))
		}
	}
}

// Vec is a 2D point.
type Vec struct{ X, Y float64 }

// FillPolygon fills a polygon with 2×2 supersampling.
func (c *Canvas) FillPolygon(pts []Vec, col color.NRGBA) {
	if len(pts) < 3 || col.A == 0 {
		return
	}
	minX, minY := pts[0].X, pts[0].Y
	maxX, maxY := minX, minY
	for _, p := range pts {
		if p.X < minX {
			minX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	x0 := int(math.Floor(minX)) - 1
	y0 := int(math.Floor(minY)) - 1
	x1 := int(math.Ceil(maxX)) + 1
	y1 := int(math.Ceil(maxY)) + 1
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 >= c.W() {
		x1 = c.W() - 1
	}
	if y1 >= c.H() {
		y1 = c.H() - 1
	}
	cr, cg, cb, ca := int(col.R), int(col.G), int(col.B), int(col.A)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			hit := 0
			for sy := 0; sy < 2; sy++ {
				for sx := 0; sx < 2; sx++ {
					if pointInPoly(float64(x)+(float64(sx)+0.5)/2, float64(y)+(float64(sy)+0.5)/2, pts) {
						hit++
					}
				}
			}
			if hit == 0 {
				continue
			}
			c.blendAt(x, y, cr, cg, cb, int(float64(ca)*float64(hit)/4+0.5))
		}
	}
}

// StrokePolyline draws a round-capped polyline. width is the full thickness.
func (c *Canvas) StrokePolyline(pts []Vec, width float64, col color.NRGBA) {
	if len(pts) < 2 || width <= 0 || col.A == 0 {
		return
	}
	half := width / 2
	minX, minY := pts[0].X, pts[0].Y
	maxX, maxY := minX, minY
	for _, p := range pts {
		if p.X < minX {
			minX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	pad := half + 1.5
	x0 := int(math.Floor(minX - pad))
	y0 := int(math.Floor(minY - pad))
	x1 := int(math.Ceil(maxX + pad))
	y1 := int(math.Ceil(maxY + pad))
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 >= c.W() {
		x1 = c.W() - 1
	}
	if y1 >= c.H() {
		y1 = c.H() - 1
	}
	// Coverage mask avoids joints stacking darker than the stroke.
	bw := x1 - x0 + 1
	bh := y1 - y0 + 1
	cover := make([]float32, bw*bh)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			best := 1e9
			for i := 0; i < len(pts)-1; i++ {
				d := distToSeg(px, py, pts[i].X, pts[i].Y, pts[i+1].X, pts[i+1].Y)
				if d < best {
					best = d
				}
			}
			cv := float32(clamp(half+0.5-best, 0, 1))
			if cv > 0 {
				cover[(y-y0)*bw+(x-x0)] = cv
			}
		}
	}
	cr, cg, cb, ca := int(col.R), int(col.G), int(col.B), int(col.A)
	for y := 0; y < bh; y++ {
		for x := 0; x < bw; x++ {
			cv := cover[y*bw+x]
			if cv <= 0 {
				continue
			}
			c.blendAt(x0+x, y0+y, cr, cg, cb, int(float64(ca)*float64(cv)+0.5))
		}
	}
}

// StarPoints returns an 8-vertex 4-point star.
func StarPoints(cx, cy, outer, inner float64) []Vec {
	pts := make([]Vec, 8)
	for i := 0; i < 8; i++ {
		ang := -math.Pi/2 + float64(i)*math.Pi/4
		r := outer
		if i%2 == 1 {
			r = inner
		}
		pts[i] = Vec{cx + math.Cos(ang)*r, cy + math.Sin(ang)*r}
	}
	return pts
}

// FlattenCubic samples a cubic Bézier.
func FlattenCubic(p0, p1, p2, p3 Vec, n int) []Vec {
	if n < 2 {
		n = 2
	}
	pts := make([]Vec, n+1)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		b0 := u * u * u
		b1 := 3 * u * u * t
		b2 := 3 * u * t * t
		b3 := t * t * t
		pts[i] = Vec{
			X: b0*p0.X + b1*p1.X + b2*p2.X + b3*p3.X,
			Y: b0*p0.Y + b1*p1.Y + b2*p2.Y + b3*p3.Y,
		}
	}
	return pts
}

func (c *Canvas) blendAt(x, y, sr, sg, sb, sa int) {
	if sa <= 0 || x < 0 || y < 0 || x >= c.W() || y >= c.H() {
		return
	}
	if sa > 255 {
		sa = 255
	}
	i := (y*c.W() + x) * 4
	dst := c.Pix[i : i+4]
	if sa >= 255 {
		dst[0], dst[1], dst[2], dst[3] = byte(sr), byte(sg), byte(sb), 255
		return
	}
	da := int(dst[3])
	if da == 0 {
		dst[0], dst[1], dst[2], dst[3] = byte(sr), byte(sg), byte(sb), byte(sa)
		return
	}
	inv := 255 - sa
	outA := sa + da*inv/255
	if outA <= 0 {
		return
	}
	dr, dg, db := int(dst[0]), int(dst[1]), int(dst[2])
	dst[0] = byte((sr*sa + dr*da*inv/255) / outA)
	dst[1] = byte((sg*sa + dg*da*inv/255) / outA)
	dst[2] = byte((sb*sa + db*da*inv/255) / outA)
	dst[3] = byte(outA)
}

func pointInPoly(x, y float64, pts []Vec) bool {
	inside := false
	j := len(pts) - 1
	for i := range pts {
		xi, yi := pts[i].X, pts[i].Y
		xj, yj := pts[j].X, pts[j].Y
		if (yi > y) != (yj > y) {
			denom := yj - yi
			if denom == 0 {
				denom = 1e-9
			}
			if x < (xj-xi)*(y-yi)/denom+xi {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

func distToSeg(px, py, ax, ay, bx, by float64) float64 {
	vx, vy := bx-ax, by-ay
	l2 := vx*vx + vy*vy
	if l2 == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*vx + (py-ay)*vy) / l2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return math.Hypot(px-(ax+t*vx), py-(ay+t*vy))
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
