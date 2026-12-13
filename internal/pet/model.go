package pet

import (
	"image/color"
	"strconv"
	"strings"
)

// Frame names select one of the aligned illustrated poses.
const (
	FrameIdle  = "idle"
	FrameLeft  = "left"
	FrameRight = "right"
	FrameMouse = "mouse"
	FrameBlink = "blink"
)

// Pose is the animator's output. Frame is the sprite to show. BobPx is a
// one- or two-pixel breathing offset. The other fields drive the older
// layered-sprite compositor used by drop-in skins that are not full frames.
type Pose struct {
	Frame string
	BobPx int

	Bob        float64
	EarWiggle  float64
	HatBounce  float64
	Blink      float64
	LeftPaw    float64
	RightPaw   float64
	MouseMode  float64
	MouseX     float64
	MouseY     float64
	MousePress float64
	Excited    float64
	KeyLeft    float64
	KeyRight   float64
	MotionL    float64
	MotionR    float64
	Phase      float64
}

// Colors is the resolved straight-alpha palette a renderer paints with.
type Colors struct {
	Body, BodyShade, BodyHi color.NRGBA
	Ear, EarInner           color.NRGBA
	Outline                 color.NRGBA
	Glasses                 color.NRGBA
	Hat, HatShade, Pompom   color.NRGBA
	Eye, Star               color.NRGBA
	Blush                   color.NRGBA
	Trunk                   color.NRGBA
	Desk, DeskEdge          color.NRGBA
	Mat, MatStitch          color.NRGBA
	Keyboard, KeyboardWell  color.NRGBA
	Key, KeyPink, KeyAccent color.NRGBA
	Mousepad, Mouse         color.NRGBA
	Drink, DrinkLid, Straw  color.NRGBA
	Shadow                  color.NRGBA
}

// PaletteJSON is the skin-file color override. Empty strings keep defaults.
type PaletteJSON struct {
	Body         string `json:"body"`
	BodyShade    string `json:"bodyShade"`
	BodyHi       string `json:"bodyHi"`
	Ear          string `json:"ear"`
	EarInner     string `json:"earInner"`
	Outline      string `json:"outline"`
	Glasses      string `json:"glasses"`
	Hat          string `json:"hat"`
	HatShade     string `json:"hatShade"`
	Pompom       string `json:"pompom"`
	Eye          string `json:"eye"`
	Star         string `json:"star"`
	Blush        string `json:"blush"`
	Trunk        string `json:"trunk"`
	Desk         string `json:"desk"`
	DeskEdge     string `json:"deskEdge"`
	Mat          string `json:"mat"`
	MatStitch    string `json:"matStitch"`
	Keyboard     string `json:"keyboard"`
	KeyboardWell string `json:"keyboardWell"`
	Key          string `json:"key"`
	KeyPink      string `json:"keyPink"`
	KeyAccent    string `json:"keyAccent"`
	Mousepad     string `json:"mousepad"`
	Mouse        string `json:"mouse"`
	Drink        string `json:"drink"`
	DrinkLid     string `json:"drinkLid"`
	Straw        string `json:"straw"`
}

// DefaultColors matches the official Yam plush: butter yellow, vermilion glasses, peach ears.
func DefaultColors() Colors {
	return Colors{
		Body:         hex("#F3D7A0"),
		BodyShade:    hex("#E0BC78"),
		BodyHi:       hex("#FFF3D4"),
		Ear:          hex("#F0D09A"),
		EarInner:     hex("#F7CDB2"),
		Outline:      hex("#3A2C28"),
		Glasses:      hex("#F04E12"),
		Hat:          hex("#F7DCB0"),
		HatShade:     hex("#E2B56E"),
		Pompom:       hex("#F2652A"),
		Eye:          hex("#1C1614"),
		Star:         hex("#FFFFFF"),
		Blush:        hex("#F3A48A"),
		Trunk:        hex("#EBD096"),
		Desk:         hex("#FFF4E6"),
		DeskEdge:     hex("#E8C9A8"),
		Mat:          hex("#FFDFF0"),
		MatStitch:    hex("#F3B4D2"),
		Keyboard:     hex("#FFF9FC"),
		KeyboardWell: hex("#F4E4EE"),
		Key:          hex("#FFFCFF"),
		KeyPink:      hex("#FFD3E7"),
		KeyAccent:    hex("#FF8A3C"),
		Mousepad:     hex("#DDF4FF"),
		Mouse:        hex("#FFFFFF"),
		Drink:        hex("#FF8E3A"),
		DrinkLid:     hex("#FFF7F0"),
		Straw:        hex("#7ED0EA"),
		Shadow:       color.NRGBA{A: 40},
	}
}

// Apply overrides any non-empty hex fields.
func (p PaletteJSON) Apply(base Colors) Colors {
	set := func(dst *color.NRGBA, s string) {
		if c, ok := parseHex(s); ok {
			*dst = c
		}
	}
	set(&base.Body, p.Body)
	set(&base.BodyShade, p.BodyShade)
	set(&base.BodyHi, p.BodyHi)
	set(&base.Ear, p.Ear)
	set(&base.EarInner, p.EarInner)
	set(&base.Outline, p.Outline)
	set(&base.Glasses, p.Glasses)
	set(&base.Hat, p.Hat)
	set(&base.HatShade, p.HatShade)
	set(&base.Pompom, p.Pompom)
	set(&base.Eye, p.Eye)
	set(&base.Star, p.Star)
	set(&base.Blush, p.Blush)
	set(&base.Trunk, p.Trunk)
	set(&base.Desk, p.Desk)
	set(&base.DeskEdge, p.DeskEdge)
	set(&base.Mat, p.Mat)
	set(&base.MatStitch, p.MatStitch)
	set(&base.Keyboard, p.Keyboard)
	set(&base.KeyboardWell, p.KeyboardWell)
	set(&base.Key, p.Key)
	set(&base.KeyPink, p.KeyPink)
	set(&base.KeyAccent, p.KeyAccent)
	set(&base.Mousepad, p.Mousepad)
	set(&base.Mouse, p.Mouse)
	set(&base.Drink, p.Drink)
	set(&base.DrinkLid, p.DrinkLid)
	set(&base.Straw, p.Straw)
	return base
}

func hex(s string) color.NRGBA {
	c, ok := parseHex(s)
	if !ok {
		return color.NRGBA{A: 255}
	}
	return c
}

func parseHex(s string) (color.NRGBA, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return color.NRGBA{}, false
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255}, true
}

func withA(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
