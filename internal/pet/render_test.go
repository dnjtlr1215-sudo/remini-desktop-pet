package pet

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestIllustratedFrames(t *testing.T) {
	skin, err := BuiltinYam()
	if err != nil {
		t.Fatal(err)
	}
	if skin.Label() != "얌 (메이)" || skin.Mode != "frames" {
		t.Fatalf("builtin %+v", skin.Label())
	}
	if skin.CanvasW != 480 {
		t.Fatalf("yam width %d", skin.CanvasW)
	}
	r := NewRenderer(skin, 1)
	var base *image.NRGBA
	var bw, bh int
	for _, frame := range []string{FrameIdle, FrameLeft, FrameRight, FrameMouse, FrameBlink} {
		img := r.Render(Pose{Frame: frame})
		if img.Bounds().Dx() < 200 || img.Bounds().Dy() < 200 {
			t.Fatalf("%s size %v", frame, img.Bounds())
		}
		if bw == 0 {
			bw, bh = img.Bounds().Dx(), img.Bounds().Dy()
			base = img
		} else if img.Bounds().Dx() != bw || img.Bounds().Dy() != bh {
			t.Fatalf("%s size %v, want %dx%d", frame, img.Bounds(), bw, bh)
		}
		if img.NRGBAAt(0, 0).A != 0 || img.NRGBAAt(bw-1, 0).A != 0 || img.NRGBAAt(0, bh-1).A != 0 {
			t.Fatalf("%s corners are not transparent", frame)
		}
		if n := countIf(img, 0, 0, bw-1, bh-1, isGreenSpill); n != 0 {
			t.Fatalf("%s has %d green-fringe pixels", frame, n)
		}
		if opaqueRatio(img) < 0.3 || opaqueRatio(img) > 0.8 {
			t.Fatalf("%s coverage %0.2f", frame, opaqueRatio(img))
		}
	}
	left := r.Render(Pose{Frame: FrameLeft})
	right := r.Render(Pose{Frame: FrameRight})
	if base.NRGBAAt(bw/2, bh/2) == left.NRGBAAt(bw/2, bh/2) && imagesEqual(base, left) {
		t.Fatal("left pose matches idle exactly")
	}
	if imagesEqual(left, right) {
		t.Fatal("left and right poses are identical")
	}
	// The shared crop keeps the body in the same place. Eyes change; the silhouette does not.
	idle := r.Render(Pose{Frame: FrameIdle})
	blink := r.Render(Pose{Frame: FrameBlink})
	if imagesEqual(idle, blink) {
		t.Fatal("blink matches idle")
	}
	ib := opaqueBox(idle, 32)
	bb := opaqueBox(blink, 32)
	if abs(ib[0]-bb[0]) > 4 || abs(ib[1]-bb[1]) > 4 || abs(ib[2]-bb[2]) > 4 || abs(ib[3]-bb[3]) > 6 {
		t.Fatalf("idle and blink are not aligned: %v vs %v", ib, bb)
	}
	if overlap := maskOverlap(idle, blink, 32); overlap < 0.9 {
		t.Fatalf("idle/blink silhouette overlap %0.3f", overlap)
	}
}

func TestAllFiveCharacters(t *testing.T) {
	lib, err := LoadLibrary(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"얌 (메이)", "조타 (원이)", "밍 (미나미)", "쩨로밍 (제나)", "리뿌 (리브)"}
	list := lib.List()
	if len(list) != len(want) {
		t.Fatalf("got %d characters", len(list))
	}
	var prev *image.NRGBA
	for i, skin := range list {
		if skin.Label() != want[i] {
			t.Fatalf("menu %d = %s, want %s", i, skin.Label(), want[i])
		}
		if skin.CanvasW != 480 {
			t.Fatalf("%s width %d", skin.ID, skin.CanvasW)
		}
		r := NewRenderer(skin, 1)
		var w, h int
		for _, frame := range []string{FrameIdle, FrameLeft, FrameRight, FrameMouse, FrameBlink} {
			img := r.Render(Pose{Frame: frame})
			if w == 0 {
				w, h = img.Bounds().Dx(), img.Bounds().Dy()
			} else if img.Bounds().Dx() != w || img.Bounds().Dy() != h {
				t.Fatalf("%s %s size changed", skin.ID, frame)
			}
			if img.NRGBAAt(0, 0).A != 0 {
				t.Fatalf("%s %s corner is opaque", skin.ID, frame)
			}
			if n := countIf(img, 0, 0, w-1, h-1, isGreenSpill); n != 0 {
				t.Fatalf("%s %s green pixels %d", skin.ID, frame, n)
			}
		}
		idle := r.Render(Pose{Frame: FrameIdle})
		if prev != nil && imagesEqual(prev, idle) {
			t.Fatalf("%s looks identical to the previous character", skin.ID)
		}
		prev = idle
	}
	if lib.Get("").ID != "yam" {
		t.Fatalf("default is %s", lib.Get("").ID)
	}
}

func TestFrameSkinOverride(t *testing.T) {
	dir := t.TempDir()
	skinDir := filepath.Join(dir, "jota")
	if err := os.MkdirAll(skinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSolid(t, filepath.Join(skinDir, "idle.png"), 8, 6, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	for _, name := range []string{"left.png", "right.png", "mouse.png", "blink.png"} {
		writeSolid(t, filepath.Join(skinDir, name), 8, 6, color.NRGBA{R: 200, A: 255})
	}
	js := `{
	  "id": "jota",
	  "name": "조타",
	  "nameEn": "JOTA",
	  "mode": "frames"
	}`
	if err := os.WriteFile(filepath.Join(skinDir, "skin.json"), []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "_template"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "_template", "skin.json"), []byte(`{"id":"nope","mode":"frames"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	lib, err := LoadLibrary([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	got := lib.Get("jota")
	if got.Name != "조타" || got.Mode != "frames" {
		t.Fatalf("%+v", got)
	}
	img := NewRenderer(got, 1).Render(Pose{Frame: FrameIdle})
	if img.NRGBAAt(1, 1).B != 30 {
		t.Fatalf("idle pixel %+v", img.NRGBAAt(1, 1))
	}
	for _, s := range lib.List() {
		if s.ID == "nope" {
			t.Fatal("template skin was loaded")
		}
	}
	if lib.Get("yam").Mode != "frames" {
		t.Fatal("builtin yam missing")
	}
}

func TestSpriteSkinPawMoves(t *testing.T) {
	dir := t.TempDir()
	skinDir := filepath.Join(dir, "dot")
	if err := os.MkdirAll(skinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSolid(t, filepath.Join(skinDir, "paw.png"), 16, 16, color.NRGBA{R: 220, G: 40, B: 40, A: 255})
	writeSolid(t, filepath.Join(skinDir, "desk.png"), 30, 10, color.NRGBA{R: 180, G: 220, B: 255, A: 255})
	js := `{
	  "id": "dot",
	  "name": "점",
	  "mode": "sprites",
	  "canvasW": 80,
	  "canvasH": 40,
	  "layers": [
	    {"role": "static", "file": "desk.png", "x": 0, "y": 30},
	    {"role": "pawLeft", "file": "paw.png", "poses": {
	      "up": {"x": 2, "y": 2},
	      "down": {"x": 40, "y": 8}
	    }}
	  ]
	}`
	if err := os.WriteFile(filepath.Join(skinDir, "skin.json"), []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	skin, err := LoadSkinFile(filepath.Join(skinDir, "skin.json"))
	if err != nil {
		t.Fatal(err)
	}
	r := NewRenderer(skin, 1)
	up := r.Render(Pose{})
	down := r.Render(Pose{LeftPaw: 1})
	if up.NRGBAAt(4, 4).R < 180 {
		t.Fatalf("up paw missing: %+v", up.NRGBAAt(4, 4))
	}
	if down.NRGBAAt(44, 12).R < 180 {
		t.Fatalf("down paw missing: %+v", down.NRGBAAt(44, 12))
	}
}

func TestPaletteOverride(t *testing.T) {
	c := (PaletteJSON{Glasses: "#112233"}).Apply(DefaultColors())
	if c.Glasses.R != 0x11 || c.Glasses.G != 0x22 || c.Glasses.B != 0x33 {
		t.Fatalf("glasses %+v", c.Glasses)
	}
	if c.Body.A != 255 {
		t.Fatal("default body should remain")
	}
}

func writeSolid(t *testing.T, path string, w, h int, c color.NRGBA) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func countIf(img *image.NRGBA, x0, y0, x1, y1 int, pred func(color.NRGBA) bool) int {
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 >= img.Bounds().Dx() {
		x1 = img.Bounds().Dx() - 1
	}
	if y1 >= img.Bounds().Dy() {
		y1 = img.Bounds().Dy() - 1
	}
	n := 0
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if pred(img.NRGBAAt(x, y)) {
				n++
			}
		}
	}
	return n
}

func blockEqual(a, b *image.NRGBA, x, y, w, h int) bool {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			if a.NRGBAAt(xx, yy) != b.NRGBAAt(xx, yy) {
				return false
			}
		}
	}
	return true
}

func imagesEqual(a, b *image.NRGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func opaqueRatio(img *image.NRGBA) float64 {
	n := 0
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] > 20 {
			n++
		}
	}
	return float64(n) / float64(img.Bounds().Dx()*img.Bounds().Dy())
}

func opaqueBox(img *image.NRGBA, thresh uint8) [4]int {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Dx(), b.Dy(), 0, 0
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if img.NRGBAAt(x, y).A < thresh {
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
	return [4]int{minX, minY, maxX, maxY}
}

func maskOverlap(a, b *image.NRGBA, thresh uint8) float64 {
	both, either := 0, 0
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			ao := a.NRGBAAt(x, y).A >= thresh
			bo := b.NRGBAAt(x, y).A >= thresh
			if ao || bo {
				either++
			}
			if ao && bo {
				both++
			}
		}
	}
	if either == 0 {
		return 0
	}
	return float64(both) / float64(either)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func isGreenSpill(c color.NRGBA) bool {
	return c.A > 24 && int(c.G) > int(c.R)+18 && int(c.G) > int(c.B)+18 && c.G > 80
}
