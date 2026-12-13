package pet

import (
	"bytes"
	"embed"
	"encoding/json"
	"image"
	"image/png"

	"reminiyampet/internal/gfx"
)

const (
	// PropAuto follows the local clock: coffee until 18:00, chicken after.
	PropAuto = "auto"
	// PropCoffee keeps the mug on the desk.
	PropCoffee = "coffee"
	// PropChicken keeps the chicken bucket on the desk.
	PropChicken = "chicken"
)

//go:embed patches/yam.png patches/jota.png patches/ming.png patches/zzeroming.png patches/ribbu.png patches/patches.json
var patchFS embed.FS

type patchSpot struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// NormalizeProp returns auto, coffee, or chicken. Anything else is auto.
func NormalizeProp(mode string) string {
	switch mode {
	case PropCoffee, PropChicken, PropAuto:
		return mode
	default:
		return PropAuto
	}
}

// ChickenActive reports whether the evening bucket should cover the mug.
// Hours 18 through 23 are chicken in auto mode. 00:00 through 17:59 stay coffee.
func ChickenActive(mode string, hour int) bool {
	switch NormalizeProp(mode) {
	case PropCoffee:
		return false
	case PropChicken:
		return true
	default:
		return hour >= 18
	}
}

func loadChickenPatch(id string) (*image.NRGBA, int, int, error) {
	var spots map[string]patchSpot
	raw, err := patchFS.ReadFile("patches/patches.json")
	if err != nil {
		return nil, 0, 0, err
	}
	if err := json.Unmarshal(raw, &spots); err != nil {
		return nil, 0, 0, err
	}
	spot, ok := spots[id]
	if !ok {
		return nil, 0, 0, nil
	}
	b, err := patchFS.ReadFile("patches/" + id + ".png")
	if err != nil {
		return nil, 0, 0, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, 0, 0, err
	}
	return toNRGBA(img), spot.X, spot.Y, nil
}

// stampPatch paints patch over a copy of base at the native sprite coordinates.
func stampPatch(base, patch *image.NRGBA, x, y int) *image.NRGBA {
	dst := image.NewNRGBA(base.Bounds())
	copy(dst.Pix, base.Pix)
	if patch == nil {
		return dst
	}
	(&gfx.Canvas{NRGBA: dst}).Blit(patch, x, y, 1)
	return dst
}
