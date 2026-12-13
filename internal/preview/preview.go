// Package preview renders the contact sheet and the typing demo with the same
// compositor the overlay uses, so the pictures match the desktop pet.
package preview

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"reminiyampet/internal/pet"
)

// Generate writes a four-pose contact sheet and an animated demo.
func Generate(pngPath, gifPath string) error {
	skin, err := pet.BuiltinYam()
	if err != nil {
		return err
	}
	r := pet.NewRenderer(skin, 1)
	panels := []struct {
		label string
		pose  pet.Pose
	}{
		{"대기", pet.Pose{Frame: pet.FrameIdle}},
		{"왼발", pet.Pose{Frame: pet.FrameLeft}},
		{"오른발", pet.Pose{Frame: pet.FrameRight}},
		{"마우스", pet.Pose{Frame: pet.FrameMouse}},
		{"깜빡", pet.Pose{Frame: pet.FrameBlink}},
	}
	frames := make([]*image.NRGBA, len(panels))
	labels := make([]string, len(panels))
	for i, p := range panels {
		frames[i] = r.Render(p.pose)
		labels[i] = p.label
	}
	sheet := composeSheet(frames, labels)
	if err := writePNG(pngPath, sheet); err != nil {
		return err
	}
	clip, err := demoAll()
	if err != nil {
		return err
	}
	return writeGIF(gifPath, clip)
}

// WriteChickenDemo renders the evening bucket on every character.
func WriteChickenDemo(path string) error {
	chars, err := pet.BuiltinCharacters()
	if err != nil {
		return err
	}
	var frames []*image.NRGBA
	for _, skin := range chars {
		r := pet.NewRenderer(skin, 1)
		r.SetChicken(true)
		for _, frame := range []string{pet.FrameIdle, pet.FrameLeft, pet.FrameRight, pet.FrameBlink} {
			frames = append(frames, r.Render(pet.Pose{Frame: frame}))
		}
	}
	return writeGIF(path, padBottom(frames))
}

// demoAll cycles every built-in character through a slap, the other paw, a blink, and the mouse.
func demoAll() ([]*image.NRGBA, error) {
	chars, err := pet.BuiltinCharacters()
	if err != nil {
		return nil, err
	}
	var out []*image.NRGBA
	for _, skin := range chars {
		r := pet.NewRenderer(skin, 1)
		a := pet.NewAnim()
		out = append(out, r.Render(a.Step(pet.Input{DT: 0.05})))
		out = append(out, r.Render(a.Step(pet.Input{DT: 0.05, KeyEdges: 1})))
		out = append(out, r.Render(a.Step(pet.Input{DT: 0.05, KeyEdges: 1})))
		for i := 0; i < 3; i++ {
			a.Step(pet.Input{DT: 0.05})
		}
		pose := a.Step(pet.Input{DT: 0.05})
		if pose.Frame != pet.FrameBlink {
			pose.Frame = pet.FrameBlink
		}
		out = append(out, r.Render(pose))
		out = append(out, r.Render(pet.Pose{Frame: pet.FrameMouse}))
	}
	return padBottom(out), nil
}

// padBottom gives every character the same canvas, with the desk along the bottom edge.
func padBottom(frames []*image.NRGBA) []*image.NRGBA {
	maxW, maxH := 0, 0
	for _, f := range frames {
		if f.Bounds().Dx() > maxW {
			maxW = f.Bounds().Dx()
		}
		if f.Bounds().Dy() > maxH {
			maxH = f.Bounds().Dy()
		}
	}
	out := make([]*image.NRGBA, len(frames))
	for i, f := range frames {
		dst := image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
		x := (maxW - f.Bounds().Dx()) / 2
		y := maxH - f.Bounds().Dy()
		draw.Draw(dst, image.Rect(x, y, x+f.Bounds().Dx(), maxH), f, f.Bounds().Min, draw.Src)
		out[i] = dst
	}
	return out
}

func composeSheet(frames []*image.NRGBA, labels []string) *image.NRGBA {
	fw, fh := frames[0].Bounds().Dx(), frames[0].Bounds().Dy()
	gap := 28
	margin := 32
	titleH := 72
	labelH := 48
	w := margin*2 + len(frames)*fw + (len(frames)-1)*gap
	h := margin + titleH + labelH + fh + margin
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	paper := color.NRGBA{R: 255, G: 248, B: 242, A: 255}
	fill(dst, paper)
	face := loadFace(40)
	small := loadFace(28)
	drawString(dst, face, margin, margin+40, "얌   REMINI", color.NRGBA{R: 58, G: 44, B: 40, A: 255})
	for i, fr := range frames {
		x := margin + i*(fw+gap)
		y := margin + titleH + labelH
		blitChecker(dst, x, y, fw, fh)
		blitOver(dst, fr, x, y)
		if i < len(labels) {
			drawString(dst, small, x+8, margin+titleH+32, labels[i], color.NRGBA{R: 240, G: 78, B: 18, A: 255})
		}
	}
	return dst
}

func blitChecker(dst *image.NRGBA, x, y, w, h int) {
	a := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	b := color.NRGBA{R: 255, G: 228, B: 240, A: 255}
	for yy := 0; yy < h; yy++ {
		for xx := 0; xx < w; xx++ {
			c := a
			if ((xx/16)+(yy/16))%2 == 1 {
				c = b
			}
			dst.SetNRGBA(x+xx, y+yy, c)
		}
	}
}

func blitOver(dst, src *image.NRGBA, ox, oy int) {
	b := src.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			s := src.NRGBAAt(x, y)
			if s.A == 0 {
				continue
			}
			dx, dy := ox+x, oy+y
			if s.A == 255 {
				dst.SetNRGBA(dx, dy, s)
				continue
			}
			d := dst.NRGBAAt(dx, dy)
			sa := int(s.A)
			inv := 255 - sa
			dst.SetNRGBA(dx, dy, color.NRGBA{
				R: uint8((int(s.R)*sa + int(d.R)*inv) / 255),
				G: uint8((int(s.G)*sa + int(d.G)*inv) / 255),
				B: uint8((int(s.B)*sa + int(d.B)*inv) / 255),
				A: 255,
			})
		}
	}
}

func fill(img *image.NRGBA, c color.NRGBA) {
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func loadFace(size float64) font.Face {
	f, err := opentype.Parse(labelFont)
	if err != nil {
		return nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     96,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil
	}
	return face
}

func drawString(dst *image.NRGBA, face font.Face, x, y int, text string, col color.NRGBA) {
	if face == nil {
		return
	}
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

func writeGIF(path string, frames []*image.NRGBA) error {
	if len(frames) == 0 {
		return nil
	}
	// Matte onto cream so the anti-aliased edge stays smooth in a 256-color GIF.
	matted := make([]*image.NRGBA, len(frames))
	bg := color.NRGBA{R: 255, G: 246, B: 238, A: 255}
	for i, fr := range frames {
		m := image.NewNRGBA(fr.Bounds())
		fill(m, bg)
		blitOver(m, fr, 0, 0)
		matted[i] = m
	}
	pal := quantize(matted, 255)
	g := &gif.GIF{LoopCount: 0}
	for _, fr := range matted {
		g.Image = append(g.Image, palettize(fr, pal))
		g.Delay = append(g.Delay, 8)
		g.Disposal = append(g.Disposal, gif.DisposalNone)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return gif.EncodeAll(f, g)
}
