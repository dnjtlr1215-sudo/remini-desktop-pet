package gfx

import (
	"image/color"
	"testing"
)

func TestEllipseCoverage(t *testing.T) {
	c := New(80, 80)
	c.FillEllipse(40, 40, 20, 20, color.NRGBA{R: 240, G: 200, B: 40, A: 255})
	center := c.NRGBAAt(40, 40)
	if center.A != 255 || center.R < 200 {
		t.Fatalf("center = %+v", center)
	}
	outside := c.NRGBAAt(2, 2)
	if outside.A != 0 {
		t.Fatalf("outside alpha = %d", outside.A)
	}
	// Edge pixel should be partially covered.
	partial := 0
	for i := 3; i < len(c.Pix); i += 4 {
		a := c.Pix[i]
		if a > 0 && a < 255 {
			partial++
		}
	}
	if partial < 20 {
		t.Fatalf("expected anti-aliased edge, partial pixels = %d", partial)
	}
}

func TestRoundRectAndSpriteCrop(t *testing.T) {
	c := New(60, 40)
	c.FillRoundRect(8, 6, 30, 18, 6, color.NRGBA{R: 255, G: 180, B: 200, A: 255})
	if c.NRGBAAt(20, 14).A != 255 {
		t.Fatal("round rect center is empty")
	}
	if c.NRGBAAt(0, 0).A != 0 {
		t.Fatal("corner should stay transparent")
	}
	sp := Crop(c.NRGBA)
	if sp.W() < 20 || sp.H() < 10 {
		t.Fatalf("crop size %dx%d origin %d,%d", sp.W(), sp.H(), sp.X, sp.Y)
	}
	if sp.Img.NRGBAAt(0, 0).A == 0 && sp.X == 0 {
		t.Fatal("crop did not trim")
	}
}

func (s *Sprite) W() int {
	if s == nil || s.Img == nil {
		return 0
	}
	return s.Img.Bounds().Dx()
}

func (s *Sprite) H() int {
	if s == nil || s.Img == nil {
		return 0
	}
	return s.Img.Bounds().Dy()
}

func TestStarAndStroke(t *testing.T) {
	c := New(48, 48)
	c.FillPolygon(StarPoints(24, 24, 14, 5), color.NRGBA{R: 255, A: 255})
	if c.NRGBAAt(24, 12).A < 200 {
		t.Fatalf("star tip alpha %d", c.NRGBAAt(24, 12).A)
	}
	c.StrokePolyline([]Vec{{8, 40}, {24, 28}, {40, 40}}, 4, color.NRGBA{G: 0, B: 0, R: 20, A: 255})
	if c.NRGBAAt(24, 28).A < 200 {
		t.Fatal("stroke joint missing")
	}
}
