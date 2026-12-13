package pet

import (
	"image/color"
	"math"

	"reminiyampet/internal/gfx"
)

// pen draws in design coordinates, scaled and optionally shifted for breathing.
type pen struct {
	c      *gfx.Canvas
	s      float64
	ox, oy float64
	col    Colors
}

func (p *pen) x(v float64) float64 { return (v + p.ox) * p.s }
func (p *pen) y(v float64) float64 { return (v + p.oy) * p.s }
func (p *pen) n(v float64) float64 { return v * p.s }

func (p *pen) ellipse(cx, cy, rx, ry float64, col color.NRGBA) {
	p.c.FillEllipse(p.x(cx), p.y(cy), p.n(rx), p.n(ry), col)
}

func (p *pen) ellipseRot(cx, cy, rx, ry, ang float64, col color.NRGBA) {
	p.c.FillEllipseRot(p.x(cx), p.y(cy), p.n(rx), p.n(ry), ang, col)
}

func (p *pen) ellipseOutlined(cx, cy, rx, ry, sw float64, fill, line color.NRGBA) {
	p.ellipse(cx, cy, rx+sw, ry+sw, line)
	p.ellipse(cx, cy, rx, ry, fill)
}

func (p *pen) round(x, y, w, h, rad float64, col color.NRGBA) {
	p.c.FillRoundRect(p.x(x), p.y(y), p.n(w), p.n(h), p.n(rad), col)
}

func (p *pen) roundOutlined(x, y, w, h, rad, sw float64, fill, line color.NRGBA) {
	p.round(x-sw, y-sw, w+2*sw, h+2*sw, rad+sw, line)
	p.round(x, y, w, h, rad, fill)
}

func (p *pen) poly(pts []gfx.Vec, col color.NRGBA) {
	out := make([]gfx.Vec, len(pts))
	for i, v := range pts {
		out[i] = gfx.Vec{X: p.x(v.X), Y: p.y(v.Y)}
	}
	p.c.FillPolygon(out, col)
}

func (p *pen) stroke(pts []gfx.Vec, width float64, col color.NRGBA) {
	if len(pts) < 2 {
		return
	}
	out := make([]gfx.Vec, len(pts))
	for i, v := range pts {
		out[i] = gfx.Vec{X: p.x(v.X), Y: p.y(v.Y)}
	}
	p.c.StrokePolyline(out, p.n(width), col)
}

func (p *pen) star(cx, cy, r float64, col color.NRGBA) {
	p.poly(gfx.StarPoints(cx, cy, r, r*0.38), col)
}

func drawDesk(p *pen) {
	// Ground shadow, then a thick board, then the pink mat and props.
	p.ellipse(AnchorX+16, DeskY+DeskH+8, 190, 12, color.NRGBA{A: 36})
	p.round(DeskX, DeskY+8, DeskW, DeskH, DeskR, p.col.DeskEdge)
	p.roundOutlined(DeskX, DeskY, DeskW, DeskH, DeskR, 3.2, p.col.Desk, p.col.Outline)
	// Soft top sheen.
	p.round(DeskX+18, DeskY+10, DeskW-36, 22, 12, withA(p.col.BodyHi, 90))

	p.roundOutlined(MatX, MatY, MatW, MatH, 18, 2.6, p.col.Mat, p.col.Outline)
	drawStitches(p, MatX+10, MatY+10, MatW-20, MatH-20, 14)

	drawDrink(p)
	p.star(96, 338, 8, p.col.KeyAccent)
	p.star(96, 338, 4, p.col.Star)

	p.roundOutlined(PadX, PadY, PadW, PadH, 16, 2.6, p.col.Mousepad, p.col.Outline)
	p.star(PadX+PadW-16, PadY+16, 7, p.col.Glasses)
	p.star(PadX+PadW-16, PadY+16, 3.2, p.col.Star)
}

func drawStitches(p *pen, x, y, w, h, rad float64) {
	// Dots follow a rounded rectangle.
	n := 26
	col := p.col.MatStitch
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		px, py := roundRectPoint(x, y, w, h, rad, t)
		p.ellipse(px, py, 1.7, 1.7, col)
	}
}

func roundRectPoint(x, y, w, h, rad, t float64) (float64, float64) {
	// Perimeter parameter 0..1, clockwise from the top edge.
	if rad > w/2 {
		rad = w / 2
	}
	if rad > h/2 {
		rad = h / 2
	}
	straight := 2*(w-2*rad) + 2*(h-2*rad)
	corners := 2 * math.Pi * rad
	total := straight + corners
	d := t * total
	top := w - 2*rad
	right := h - 2*rad
	bot := top
	left := right
	arc := math.Pi / 2 * rad
	switch {
	case d < top:
		return x + rad + d, y
	case d < top+arc:
		a := -math.Pi/2 + (d-top)/rad
		return x + w - rad + math.Cos(a)*rad, y + rad + math.Sin(a)*rad
	case d < top+arc+right:
		return x + w, y + rad + (d - top - arc)
	case d < top+arc+right+arc:
		a := 0 + (d-top-arc-right)/rad
		return x + w - rad + math.Cos(a)*rad, y + h - rad + math.Sin(a)*rad
	case d < top+2*arc+right+bot:
		return x + w - rad - (d - top - 2*arc - right), y + h
	case d < top+2*arc+right+bot+arc:
		a := math.Pi/2 + (d-top-2*arc-right-bot)/rad
		return x + rad + math.Cos(a)*rad, y + h - rad + math.Sin(a)*rad
	case d < top+3*arc+right+bot+left:
		return x, y + h - rad - (d - top - 3*arc - right - bot)
	default:
		a := math.Pi + (d-top-3*arc-right-bot-left)/rad
		return x + rad + math.Cos(a)*rad, y + rad + math.Sin(a)*rad
	}
}

func drawDrink(p *pen) {
	x, y := DrinkX, DrinkY
	p.roundOutlined(x, y, 38, 52, 10, 2.8, p.col.Drink, p.col.Outline)
	p.round(x+5, y+8, 9, 32, 4, withA(p.col.BodyHi, 110))
	p.star(x+22, y+28, 6, withA(p.col.Star, 230))
	// Lid and a peek of cream.
	p.ellipse(x+19, y+2, 22, 9, p.col.Outline)
	p.ellipse(x+19, y+1, 19, 7, p.col.DrinkLid)
	p.ellipse(x+19, y-2, 12, 6, withA(p.col.BodyHi, 255))
	// Straw.
	p.stroke([]gfx.Vec{{x + 26, y}, {x + 34, y - 8}, {x + 40, y - 26}}, 4.2, p.col.Outline)
	p.stroke([]gfx.Vec{{x + 26, y}, {x + 34, y - 8}, {x + 40, y - 26}}, 2.2, p.col.Straw)
}

func drawBody(p *pen) {
	p.ellipseOutlined(BodyX, BodyY, BodyRX, BodyRY, 4, p.col.Body, p.col.Outline)
	p.ellipse(BodyX+4, BodyY+16, BodyRX*0.62, BodyRY*0.42, withA(p.col.BodyShade, 120))
	p.ellipse(BodyX-18, BodyY-16, 26, 16, withA(p.col.BodyHi, 100))
}

func drawEar(p *pen, cx, cy, ang float64, tag bool) {
	p.ellipseRot(cx, cy, EarRX+4, EarRY+4, ang, p.col.Outline)
	p.ellipseRot(cx, cy, EarRX, EarRY, ang, p.col.Ear)
	p.ellipseRot(cx, cy+3, EarRX*0.58, EarRY*0.55, ang, p.col.EarInner)
	p.ellipseRot(cx-6, cy-12, 16, 10, ang, withA(p.col.BodyHi, 80))
	// A soft fold so the ear reads as floppy, not a mouse ear.
	fold := []gfx.Vec{
		{cx - 10, cy - 8},
		{cx + 6, cy + 10},
		{cx + 18, cy + 22},
	}
	if ang > 0 {
		for i := range fold {
			fold[i].X = cx - (fold[i].X - cx)
		}
	}
	p.stroke(fold, 2.4, withA(p.col.Outline, 90))
	if tag {
		p.roundOutlined(cx+28, cy+34, 16, 22, 3, 2, p.col.BodyHi, p.col.Outline)
		p.round(cx+32, cy+42, 8, 3, 1, p.col.Glasses)
	}
}

func drawHead(p *pen) {
	p.ellipseOutlined(HeadX, HeadY, HeadRX, HeadRY, 4.2, p.col.Body, p.col.Outline)
	p.ellipse(HeadX+10, HeadY+24, HeadRX*0.72, HeadRY*0.48, withA(p.col.BodyShade, 70))
	p.ellipse(HeadX-24, HeadY-28, 32, 20, withA(p.col.BodyHi, 130))
	// Cheeks.
	p.ellipse(HeadX-64, HeadY+34, 16, 10, withA(p.col.Blush, 110))
	p.ellipse(HeadX+64, HeadY+34, 16, 10, withA(p.col.Blush, 110))
	// Trunk, in front of the muzzle.
	p.ellipseOutlined(TrunkX, TrunkY, TrunkRX, TrunkRY, 3.4, p.col.Trunk, p.col.Outline)
	p.ellipse(TrunkX-4, TrunkY-10, 7, 8, withA(p.col.BodyHi, 140))
	p.round(TrunkX-13, TrunkY-6, 26, 4.2, 2, p.col.Eye)
	p.round(TrunkX-12, TrunkY+8, 24, 4.2, 2, p.col.Eye)
}

func drawGlasses(p *pen) {
	lx := AnchorX - LensDX
	rx := AnchorX + LensDX
	ring := func(cx float64) {
		p.stroke(circlePts(cx, LensY, LensR, 56), 6.4, p.col.Glasses)
		// Gloss on the upper-left of the frame.
		p.stroke(arcPts(cx, LensY, LensR+0.5, -2.55, -1.35, 10), 2.6, withA(p.col.Star, 230))
	}
	ring(lx)
	ring(rx)
	// Bridge and temples.
	p.stroke([]gfx.Vec{{lx + LensR - 2, LensY}, {rx - LensR + 2, LensY}}, 5.2, p.col.Glasses)
	p.stroke([]gfx.Vec{{lx - LensR + 1, LensY - 2}, {lx - LensR - 16, LensY - 10}}, 4.2, p.col.Glasses)
	p.stroke([]gfx.Vec{{rx + LensR - 1, LensY - 2}, {rx + LensR + 16, LensY - 10}}, 4.2, p.col.Glasses)
}

func drawForelock(p *pen) {
	// Embroidered ω on the forehead, sitting between the hat brim and the glasses.
	w := 6.2
	left := gfx.FlattenCubic(
		gfx.Vec{ForeX - 36, ForeY + 2},
		gfx.Vec{ForeX - 40, ForeY - 26},
		gfx.Vec{ForeX - 12, ForeY - 28},
		gfx.Vec{ForeX - 4, ForeY + 4},
		16,
	)
	right := gfx.FlattenCubic(
		gfx.Vec{ForeX + 4, ForeY + 4},
		gfx.Vec{ForeX + 12, ForeY - 28},
		gfx.Vec{ForeX + 40, ForeY - 26},
		gfx.Vec{ForeX + 36, ForeY + 2},
		16,
	)
	p.stroke(left, w, p.col.Eye)
	p.stroke(right, w, p.col.Eye)
}

func drawHat(p *pen) {
	tip := gfx.Vec{PomX, HatTipY}
	bl := gfx.Vec{PomX - HatHalfW, HatBaseY}
	br := gfx.Vec{PomX + HatHalfW, HatBaseY}
	p.poly([]gfx.Vec{
		{tip.X, tip.Y - 6},
		{bl.X - 6, bl.Y + 4},
		{br.X + 6, br.Y + 4},
	}, p.col.Outline)
	p.poly([]gfx.Vec{tip, bl, br}, p.col.Hat)
	// Cel shade on the right of the cone.
	p.poly([]gfx.Vec{tip, {PomX + 4, HatBaseY}, br}, p.col.HatShade)
	p.ellipse(PomX-10, (HatTipY+HatBaseY)/2, 8, 16, withA(p.col.BodyHi, 70))
	// Band where the cone sits on the head.
	p.ellipse(PomX, HatBaseY, HatHalfW+3, 8, p.col.Outline)
	p.ellipse(PomX, HatBaseY-1, HatHalfW-1, 6, p.col.HatShade)
	// Pompom.
	p.ellipseOutlined(PomX, PomY, PomR, PomR, 3.2, p.col.Pompom, p.col.Outline)
	p.ellipse(PomX-4, PomY-5, 5.5, 4.5, withA(p.col.Star, 200))
}

func drawEyes(p *pen, blink, excited float64) {
	lx := AnchorX - LensDX
	rx := AnchorX + LensDX
	open := 1 - blink
	if open < 0 {
		open = 0
	}
	scale := 1 + 0.08*excited
	ry := EyeRY * open * scale
	erx := EyeRX * scale
	starR := 8.2 * open * (1 + 0.4*excited)
	drawEye := func(cx float64) {
		if ry > 1.2 {
			p.ellipse(cx, LensY+1, erx, ry, p.col.Eye)
			if starR > 1.5 {
				p.star(cx, LensY+1, starR, p.col.Star)
			}
		}
		if blink > 0.35 {
			a := uint8(clamp(blink, 0, 1) * 255)
			p.stroke(gfx.FlattenCubic(
				gfx.Vec{cx - EyeRX, LensY + 2},
				gfx.Vec{cx - EyeRX*0.4, LensY - 3},
				gfx.Vec{cx + EyeRX*0.4, LensY - 3},
				gfx.Vec{cx + EyeRX, LensY + 2},
				8,
			), 3.6, withA(p.col.Eye, a))
		}
	}
	drawEye(lx)
	drawEye(rx)
	if excited > 0.45 {
		extra := withA(p.col.Blush, uint8(70*excited))
		p.ellipse(HeadX-64, HeadY+34, 18, 11, extra)
		p.ellipse(HeadX+64, HeadY+34, 18, 11, extra)
	}
}

func drawKeyboard(p *pen, pressL, pressR float64) {
	p.round(KeyX+2, KeyY+5, KeyW, KeyH, 14, color.NRGBA{A: 32})
	p.roundOutlined(KeyX, KeyY, KeyW, KeyH, 14, 3, p.col.Keyboard, p.col.Outline)
	p.round(KeyX+8, KeyY+8, KeyW-16, KeyH-16, 10, p.col.KeyboardWell)
	// Tiny orange badge, like a keycap accent matching the glasses.
	p.ellipse(KeyX+KeyW-16, KeyY+13, 4.2, 4.2, p.col.Outline)
	p.ellipse(KeyX+KeyW-16, KeyY+13, 2.6, 2.6, p.col.Glasses)

	cols, rows := 6, 2
	padX, padY := 16.0, 22.0
	gapX, gapY := 6.0, 6.0
	innerW := KeyW - padX*2
	keyW := (innerW - gapX*float64(cols-1)) / float64(cols)
	keyH := 16.0
	cx := KeyX + KeyW/2
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			kx := KeyX + padX + float64(col)*(keyW+gapX)
			ky := KeyY + padY + float64(row)*(keyH+gapY)
			mid := kx + keyW/2
			press := pressR
			if mid < cx {
				press = pressL
			}
			if press < 0 {
				press = 0
			}
			if press > 1 {
				press = 1
			}
			dep := 0.0
			if press > 0.35 {
				dep = (press - 0.35) / 0.65 * 3.4
			}
			fill := p.col.Key
			switch {
			case row == 0 && col == 0:
				fill = p.col.KeyAccent
			case (row+col)%3 == 0:
				fill = p.col.KeyPink
			}
			p.roundOutlined(kx, ky+dep, keyW, keyH, 3.5, 1.6, fill, p.col.Outline)
			if dep < 1 {
				p.round(kx+2, ky+dep+1.5, keyW-4, 3, 1.2, withA(p.col.Star, 140))
			}
		}
	}
	// Spacebar.
	spaceW := keyW*3 + gapX*2
	spaceX := KeyX + (KeyW-spaceW)/2
	spaceY := KeyY + padY + 2*(keyH+gapY)
	dep := 0.0
	if pressL > pressR {
		dep = pressL
	} else {
		dep = pressR
	}
	if dep > 0.35 {
		dep = (dep - 0.35) / 0.65 * 2.2
	} else {
		dep = 0
	}
	p.roundOutlined(spaceX, spaceY+dep, spaceW, keyH, 4, 1.6, p.col.Key, p.col.Outline)
}

func drawMouse(p *pen, ox, oy, press float64) {
	cx := MouseX + ox
	cy := MouseY + oy + press*4
	ry := 25 * (1 - 0.14*press)
	rx := 17 * (1 + 0.06*press)
	p.ellipse(cx+1, cy+3, rx, ry, color.NRGBA{A: 28})
	p.ellipseOutlined(cx, cy, rx, ry, 2.8, p.col.Mouse, p.col.Outline)
	// Split and orange wheel.
	p.stroke([]gfx.Vec{{cx, cy - ry*0.55}, {cx, cy - 2}}, 2.2, p.col.Outline)
	p.roundOutlined(cx-3.2, cy-8, 6.4, 10, 3, 1.4, p.col.Glasses, p.col.Outline)
	p.ellipse(cx-5, cy-ry*0.35, 4, 6, withA(p.col.BodyHi, 160))
}

func drawArm(p *pen, x0, y0, x1, y1 float64) {
	// Soft curve so the reach to the mouse still looks like a plush arm.
	mx := (x0+x1)/2 + (y1-y0)*0.06
	my := (y0+y1)/2 - 10
	pts := flattenQuad(gfx.Vec{x0, y0}, gfx.Vec{mx, my}, gfx.Vec{x1, y1}, 10)
	p.stroke(pts, 36, p.col.Outline)
	p.stroke(pts, 28, p.col.Body)
	p.stroke(pts, 10, withA(p.col.BodyHi, 90))
}

func drawPaw(p *pen, x, y, down float64) {
	if down < 0 {
		down = 0
	}
	if down > 1 {
		down = 1
	}
	rx := PawRX * (1 + 0.18*down)
	ry := PawRY * (1 - 0.22*down)
	p.ellipse(x, y+6, rx*0.8, 7, color.NRGBA{A: uint8(24 + 40*down)})
	p.ellipseOutlined(x, y, rx, ry, 3.3, p.col.Body, p.col.Outline)
	p.ellipse(x+2, y+ry*0.28, rx*0.62, ry*0.38, withA(p.col.BodyShade, 90))
	p.ellipse(x-rx*0.28, y-ry*0.32, rx*0.34, ry*0.26, withA(p.col.BodyHi, 170))
}

func drawMotion(p *pen, x, y, dir, amount float64) {
	if amount < 0.08 {
		return
	}
	col := withA(p.col.Glasses, uint8(clamp(amount, 0, 1)*220))
	for i := 0; i < 3; i++ {
		yy := y - 14 + float64(i)*12
		p.stroke([]gfx.Vec{
			{x + dir*32, yy},
			{x + dir*48, yy - 3},
		}, 2.6, col)
	}
}

func drawSparkles(p *pen, excited, phase float64) {
	if excited < 0.35 {
		return
	}
	spots := []struct{ ang, rad, r float64 }{
		{0.2, 112, 8},
		{2.3, 126, 6.5},
		{4.1, 100, 7},
		{5.4, 132, 5},
	}
	for i, s := range spots {
		ang := s.ang + phase*1.4
		cx := HeadX + math.Cos(ang)*s.rad
		cy := HeadY - 10 + math.Sin(ang)*s.rad*0.62
		tw := 0.55 + 0.45*math.Sin(phase*6+float64(i))
		a := uint8(clamp(excited*tw, 0, 1) * 255)
		col := p.col.Star
		if i%2 == 1 {
			col = p.col.KeyAccent
		}
		p.star(cx, cy, s.r, withA(col, a))
	}
}

func circlePts(cx, cy, r float64, n int) []gfx.Vec {
	pts := make([]gfx.Vec, n+1)
	for i := 0; i <= n; i++ {
		a := float64(i) / float64(n) * math.Pi * 2
		pts[i] = gfx.Vec{X: cx + math.Cos(a)*r, Y: cy + math.Sin(a)*r}
	}
	return pts
}

func arcPts(cx, cy, r, a0, a1 float64, n int) []gfx.Vec {
	pts := make([]gfx.Vec, n+1)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		a := a0 + (a1-a0)*t
		pts[i] = gfx.Vec{X: cx + math.Cos(a)*r, Y: cy + math.Sin(a)*r}
	}
	return pts
}

func flattenQuad(p0, p1, p2 gfx.Vec, n int) []gfx.Vec {
	pts := make([]gfx.Vec, n+1)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		pts[i] = gfx.Vec{
			X: u*u*p0.X + 2*u*t*p1.X + t*t*p2.X,
			Y: u*u*p0.Y + 2*u*t*p1.Y + t*t*p2.Y,
		}
	}
	return pts
}

func pawPoint(upX, upY, restX, restY, downX, downY, amount float64) (float64, float64) {
	if amount < 0 {
		amount = 0
	}
	if amount > 1 {
		amount = 1
	}
	if amount <= 0.22 {
		t := amount / 0.22
		return lerp(upX, restX, t), lerp(upY, restY, t)
	}
	t := (amount - 0.22) / 0.78
	return lerp(restX, downX, t), lerp(restY, downY, t)
}
