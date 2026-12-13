package pet

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"
)

//go:embed frames/yam frames/jota frames/ming frames/zzeroming frames/ribbu
var characterFS embed.FS

type characterMeta struct {
	ID     string
	Name   string
	NameEn string
}

// The menu order. Yam is first so a new install starts on 얌 (메이).
var characterOrder = []characterMeta{
	{ID: "yam", Name: "얌", NameEn: "메이"},
	{ID: "jota", Name: "조타", NameEn: "원이"},
	{ID: "ming", Name: "밍", NameEn: "미나미"},
	{ID: "zzeroming", Name: "쩨로밍", NameEn: "제나"},
	{ID: "ribbu", Name: "리뿌", NameEn: "리브"},
}

func loadEmbeddedFrames(id string) (map[string]*image.NRGBA, int, int, error) {
	out := map[string]*image.NRGBA{}
	var w, h int
	for _, name := range []string{FrameIdle, FrameLeft, FrameRight, FrameMouse, FrameBlink} {
		b, err := characterFS.ReadFile("frames/" + id + "/" + name + ".png")
		if err != nil {
			return nil, 0, 0, err
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			return nil, 0, 0, fmt.Errorf("%s/%s: %w", id, name, err)
		}
		n := toNRGBA(img)
		if w == 0 {
			w, h = n.Bounds().Dx(), n.Bounds().Dy()
		} else if n.Bounds().Dx() != w || n.Bounds().Dy() != h {
			return nil, 0, 0, fmt.Errorf("%s/%s is %dx%d, want %dx%d", id, name, n.Bounds().Dx(), n.Bounds().Dy(), w, h)
		}
		out[name] = n
	}
	return out, w, h, nil
}

func loadCharacter(meta characterMeta) (*Skin, error) {
	imgs, w, h, err := loadEmbeddedFrames(meta.ID)
	if err != nil {
		return nil, err
	}
	patch, px, py, err := loadChickenPatch(meta.ID)
	if err != nil {
		return nil, err
	}
	return &Skin{
		ID:       meta.ID,
		Name:     meta.Name,
		NameEn:   meta.NameEn,
		Mode:     "frames",
		CanvasW:  w,
		CanvasH:  h,
		Colors:   DefaultColors(),
		images:   imgs,
		chicken:  patch,
		chickenX: px,
		chickenY: py,
	}, nil
}

// BuiltinCharacters returns the five illustrated characters in menu order.
func BuiltinCharacters() ([]*Skin, error) {
	out := make([]*Skin, 0, len(characterOrder))
	for _, meta := range characterOrder {
		skin, err := loadCharacter(meta)
		if err != nil {
			return nil, err
		}
		out = append(out, skin)
	}
	return out, nil
}
