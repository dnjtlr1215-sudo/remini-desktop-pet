package pet

import (
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"reminiyampet/internal/gfx"
)

//go:embed defaults/yam.json
var defaults embed.FS

// LayerSpec is one PNG in a sprite skin. Roles are interpreted by the compositor,
// so a new character is a folder of PNGs plus this JSON — no code changes.
type LayerSpec struct {
	Role    string           `json:"role"`
	File    string           `json:"file"`
	X       int              `json:"x"`
	Y       int              `json:"y"`
	Blink   string           `json:"blink,omitempty"`
	Pressed string           `json:"pressed,omitempty"`
	Travel  float64          `json:"travel,omitempty"`
	Poses   map[string]Point `json:"poses,omitempty"`
}

// Point is a top-left pixel on the skin canvas.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// FrameFiles names the five aligned PNGs of a character.
type FrameFiles struct {
	Idle  string `json:"idle"`
	Left  string `json:"left"`
	Right string `json:"right"`
	Mouse string `json:"mouse"`
	Blink string `json:"blink"`
}

// Skin is a character the overlay can switch to.
type Skin struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	NameEn  string      `json:"nameEn"`
	Mode    string      `json:"mode"`
	CanvasW int         `json:"canvasW"`
	CanvasH int         `json:"canvasH"`
	Palette PaletteJSON `json:"palette"`
	Layers  []LayerSpec `json:"layers"`
	Frames  FrameFiles  `json:"frames"`

	ChickenFile string `json:"chickenFile,omitempty"`
	ChickenX    int    `json:"chickenX,omitempty"`
	ChickenY    int    `json:"chickenY,omitempty"`

	Colors   Colors                  `json:"-"`
	Dir      string                  `json:"-"`
	images   map[string]*image.NRGBA `json:"-"`
	chicken  *image.NRGBA            `json:"-"`
	chickenX int                     `json:"-"`
	chickenY int                     `json:"-"`
}

// Label is the menu text, for example "얌 (YAM)".
func (s *Skin) Label() string {
	if s.NameEn != "" && s.Name != "" {
		return s.Name + " (" + s.NameEn + ")"
	}
	if s.Name != "" {
		return s.Name
	}
	return s.ID
}

func (s *Skin) canvasSize() (int, int) {
	w, h := s.CanvasW, s.CanvasH
	if w <= 0 {
		w = DesignW
	}
	if h <= 0 {
		h = DesignH
	}
	return w, h
}

// Library is the built-in Yam plus any skins discovered beside the executable.
type Library struct {
	order []*Skin
	byID  map[string]*Skin
}

// BuiltinYam is the default character, 얌 (메이).
func BuiltinYam() (*Skin, error) {
	return loadCharacter(characterOrder[0])
}

func mustBuiltin() *Skin {
	s, err := BuiltinYam()
	if err != nil {
		panic(err)
	}
	return s
}

// LoadLibrary starts from the five built-in characters, then loads skins/<id>/skin.json.
// Folders whose names start with "." or "_" are templates and are ignored.
// An external frames skin with the same id replaces the embedded art.
func LoadLibrary(dirs []string) (*Library, error) {
	chars, err := BuiltinCharacters()
	if err != nil {
		return nil, err
	}
	lib := &Library{byID: map[string]*Skin{}, order: chars}
	for _, skin := range chars {
		lib.byID[skin.ID] = skin
	}
	seen := map[string]bool{}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		if seen[dir] {
			continue
		}
		seen[dir] = true
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		sort.Strings(names)
		for _, name := range names {
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				continue
			}
			path := filepath.Join(dir, name, "skin.json")
			skin, err := LoadSkinFile(path)
			if err != nil {
				continue
			}
			if prev, ok := lib.byID[skin.ID]; ok && prev.Mode == "frames" && skin.Mode != "frames" {
				continue
			}
			if prev, ok := lib.byID[skin.ID]; ok {
				for i, s := range lib.order {
					if s == prev {
						lib.order[i] = skin
						break
					}
				}
			} else {
				lib.order = append(lib.order, skin)
			}
			lib.byID[skin.ID] = skin
		}
	}
	return lib, nil
}

// List returns skins in menu order.
func (l *Library) List() []*Skin {
	out := make([]*Skin, len(l.order))
	copy(out, l.order)
	return out
}

// Get returns a skin by id, or Yam if id is unknown.
func (l *Library) Get(id string) *Skin {
	if s, ok := l.byID[id]; ok {
		return s
	}
	if s, ok := l.byID["yam"]; ok {
		return s
	}
	if len(l.order) > 0 {
		return l.order[0]
	}
	return mustBuiltin()
}

// LoadSkinFile reads one skin.json. Sprite skins also decode their PNGs.
func LoadSkinFile(path string) (*Skin, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseSkin(b, filepath.Dir(path))
}

func parseSkin(b []byte, dir string) (*Skin, error) {
	var s Skin
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	if s.ID == "" {
		return nil, fmt.Errorf("skin %s: missing id", dir)
	}
	if s.Mode == "" {
		s.Mode = "procedural"
	}
	s.Dir = dir
	s.Colors = s.Palette.Apply(DefaultColors())
	switch s.Mode {
	case "sprites":
		if err := s.loadImages(); err != nil {
			return nil, err
		}
	case "frames":
		if err := s.loadFrames(); err != nil {
			return nil, err
		}
	}
	return &s, nil
}

func (s *Skin) loadFrames() error {
	s.images = map[string]*image.NRGBA{}
	files := map[string]string{
		FrameIdle:  s.Frames.Idle,
		FrameLeft:  s.Frames.Left,
		FrameRight: s.Frames.Right,
		FrameMouse: s.Frames.Mouse,
		FrameBlink: s.Frames.Blink,
	}
	var w, h int
	for name, file := range files {
		if file == "" {
			file = name + ".png"
		}
		f, err := os.Open(filepath.Join(s.Dir, file))
		if err != nil {
			return fmt.Errorf("skin %s: %w", s.ID, err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("skin %s: %s: %w", s.ID, file, err)
		}
		n := toNRGBA(img)
		if w == 0 {
			w, h = n.Bounds().Dx(), n.Bounds().Dy()
		} else if n.Bounds().Dx() != w || n.Bounds().Dy() != h {
			return fmt.Errorf("skin %s: %s is %dx%d, want %dx%d", s.ID, file, n.Bounds().Dx(), n.Bounds().Dy(), w, h)
		}
		s.images[name] = n
	}
	s.CanvasW, s.CanvasH = w, h
	if s.ChickenFile != "" {
		f, err := os.Open(filepath.Join(s.Dir, s.ChickenFile))
		if err != nil {
			return fmt.Errorf("skin %s: %w", s.ID, err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("skin %s: %s: %w", s.ID, s.ChickenFile, err)
		}
		s.chicken = toNRGBA(img)
		s.chickenX, s.chickenY = s.ChickenX, s.ChickenY
	}
	return nil
}

func (s *Skin) loadImages() error {
	s.images = map[string]*image.NRGBA{}
	need := map[string]struct{}{}
	for _, layer := range s.Layers {
		if layer.File != "" {
			need[layer.File] = struct{}{}
		}
		if layer.Blink != "" {
			need[layer.Blink] = struct{}{}
		}
		if layer.Pressed != "" {
			need[layer.Pressed] = struct{}{}
		}
	}
	for name := range need {
		f, err := os.Open(filepath.Join(s.Dir, name))
		if err != nil {
			return fmt.Errorf("skin %s: %w", s.ID, err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("skin %s: %s: %w", s.ID, name, err)
		}
		s.images[name] = toNRGBA(img)
	}
	return nil
}

func toNRGBA(img image.Image) *image.NRGBA {
	if n, ok := img.(*image.NRGBA); ok {
		return n
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func compositeSprites(skin *Skin, pose Pose) *image.NRGBA {
	w, h := skin.canvasSize()
	dst := gfx.New(w, h)
	for _, layer := range skin.Layers {
		img := skin.images[layer.File]
		x, y := layer.X, layer.Y
		alpha := 1.0
		switch layer.Role {
		case "bob":
			y += int(mathRound(pose.Bob))
			if pose.Blink >= 0.5 && layer.Blink != "" {
				if alt := skin.images[layer.Blink]; alt != nil {
					img = alt
				}
			}
		case "pawLeft":
			x, y = lerpLayer(layer, pose.LeftPaw)
			y += int(mathRound(pose.Bob))
		case "pawRight":
			x, y = lerpLayer(layer, pose.RightPaw)
			if m, ok := layer.Poses["mouse"]; ok && pose.MouseMode > 0 {
				x = lerpInt(x, m.X, pose.MouseMode)
				y = lerpInt(y, m.Y, pose.MouseMode)
			}
			y += int(mathRound(pose.Bob))
		case "mouse":
			travel := layer.Travel
			if travel == 0 {
				travel = 12
			}
			x += int(mathRound(pose.MouseX * travel))
			y += int(mathRound(pose.MouseY*travel + pose.MousePress*4))
			if pose.MousePress >= 0.5 && layer.Pressed != "" {
				if alt := skin.images[layer.Pressed]; alt != nil {
					img = alt
				}
			}
		case "sparkle":
			if pose.Excited < 0.45 {
				continue
			}
			alpha = pose.Excited
		case "keyLeft":
			if pose.KeyLeft < 0.35 {
				continue
			}
		case "keyRight":
			if pose.KeyRight < 0.35 {
				continue
			}
		default:
			// static
		}
		if img == nil {
			continue
		}
		dst.Blit(img, x, y, alpha)
	}
	return dst.NRGBA
}

func lerpLayer(layer LayerSpec, amount float64) (int, int) {
	up, okU := layer.Poses["up"]
	if !okU {
		up = Point{layer.X, layer.Y}
	}
	down, okD := layer.Poses["down"]
	if !okD {
		down = up
	}
	rest, okR := layer.Poses["rest"]
	if amount < 0 {
		amount = 0
	}
	if amount > 1 {
		amount = 1
	}
	if okR && amount <= 0.22 {
		t := amount / 0.22
		return lerpInt(up.X, rest.X, t), lerpInt(up.Y, rest.Y, t)
	}
	src := up
	t := amount
	if okR {
		src = rest
		t = (amount - 0.22) / 0.78
	}
	return lerpInt(src.X, down.X, t), lerpInt(src.Y, down.Y, t)
}

func lerpInt(a, b int, t float64) int {
	return int(mathRound(float64(a) + (float64(b)-float64(a))*t))
}

func mathRound(v float64) float64 {
	if v < 0 {
		return float64(int(v - 0.5))
	}
	return float64(int(v + 0.5))
}
