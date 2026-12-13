package pet

import (
	"fmt"
	"image"
	"math"

	"reminiyampet/internal/gfx"
)

// Renderer paints a skin. It caches the static Yam layers so animation stays at frame rate.
// A renderer is used from one goroutine.
type Renderer struct {
	skin       *Skin
	scale      float64
	cache      layerCache
	frameScale float64
	chicken    bool
	day        map[string]*image.NRGBA
	night      map[string]*image.NRGBA
}

type layerCache struct {
	key                      string
	desk, body, earL, earR   *gfx.Sprite
	head, glasses, fore, hat *gfx.Sprite
}

// NewRenderer draws skin at scale (1 = 560×480). Nil skin uses built-in Yam.
func NewRenderer(skin *Skin, scale float64) *Renderer {
	if skin == nil {
		skin = mustBuiltin()
	}
	if scale <= 0 {
		scale = 1
	}
	return &Renderer{skin: skin, scale: scale}
}

// SetSkin switches characters and drops the layer cache.
func (r *Renderer) SetSkin(skin *Skin) {
	if skin == nil {
		return
	}
	r.skin = skin
	r.cache.key = ""
	r.day, r.night = nil, nil
}

// SetScale changes the pixel size. Procedural skins repaint crisply at the new size.
func (r *Renderer) SetScale(scale float64) {
	if scale <= 0 {
		scale = 1
	}
	r.scale = scale
	r.cache.key = ""
	r.day, r.night = nil, nil
}

// SetChicken chooses the evening bucket or the daytime mug.
// Both versions are cached, so flipping this does not rebuild pixels.
func (r *Renderer) SetChicken(on bool) { r.chicken = on }

// Chicken reports whether the bucket is the active desk prop.
func (r *Renderer) Chicken() bool { return r.chicken }

// Scale is the current multiplier.
func (r *Renderer) Scale() float64 { return r.scale }

// Skin is the current character.
func (r *Renderer) Skin() *Skin { return r.skin }

// Size is the frame size in pixels.
func (r *Renderer) Size() (int, int) {
	if r.skin != nil && (r.skin.Mode == "sprites" || r.skin.Mode == "frames") {
		w, h := r.skin.canvasSize()
		return int(math.Round(float64(w) * r.scale)), int(math.Round(float64(h) * r.scale))
	}
	return int(math.Round(DesignW * r.scale)), int(math.Round(DesignH * r.scale))
}

// Render composites one frame. The same base layers are reused across poses,
// so the body does not flicker when the paws move.
func (r *Renderer) Render(pose Pose) *image.NRGBA {
	if r.skin != nil && r.skin.Mode == "frames" {
		return r.renderFrame(pose)
	}
	if r.skin != nil && r.skin.Mode == "sprites" {
		frame := compositeSprites(r.skin, pose)
		if r.scale == 1 {
			return frame
		}
		w, h := r.Size()
		return gfx.ScaleNRGBA(frame, w, h)
	}
	r.ensure()
	w, h := r.Size()
	dst := gfx.New(w, h)
	s := r.scale
	bob := int(math.Round(pose.Bob * s))
	wig := int(math.Round(pose.EarWiggle * s))
	hat := bob + int(math.Round(pose.HatBounce*s))

	dst.BlitSprite(r.cache.desk, 0, 0)
	dst.BlitSprite(r.cache.body, 0, bob)
	dst.BlitSprite(r.cache.earL, -wig, bob)
	dst.BlitSprite(r.cache.earR, wig, bob)
	dst.BlitSprite(r.cache.head, 0, bob)

	char := &pen{c: dst, s: s, oy: pose.Bob, col: r.skin.Colors}
	drawEyes(char, pose.Blink, pose.Excited)
	dst.BlitSprite(r.cache.glasses, 0, bob)
	dst.BlitSprite(r.cache.hat, 0, hat)
	// The curl sits on the forehead, in front of the hat brim.
	dst.BlitSprite(r.cache.fore, 0, bob)

	lx, ly := pawPoint(PawLUpX, PawLUpY, PawLRestX, PawLRestY, PawLDownX, PawLDownY, pose.LeftPaw)
	rx, ry, squash := rightPaw(pose)
	drawArm(char, ShoulderLX, ShoulderY, lx, ly)
	drawArm(char, ShoulderRX, ShoulderY, rx, ry)

	world := &pen{c: dst, s: s, col: r.skin.Colors}
	drawKeyboard(world, pose.KeyLeft, pose.KeyRight)
	drawMouse(world, pose.MouseX*14, pose.MouseY*10, pose.MousePress)

	drawPaw(char, lx, ly, pose.LeftPaw)
	drawPaw(char, rx, ry, squash)
	drawMotion(char, lx, ly, -1, pose.MotionL)
	drawMotion(char, rx, ry, 1, pose.MotionR)
	drawSparkles(char, pose.Excited, pose.Phase)
	return dst.NRGBA
}

func (r *Renderer) renderFrame(pose Pose) *image.NRGBA {
	r.ensureFrames()
	name := pose.Frame
	if name == "" {
		name = FrameIdle
	}
	set := r.day
	if r.chicken && r.night != nil {
		set = r.night
	}
	src := set[name]
	if src == nil {
		src = set[FrameIdle]
	}
	if src == nil {
		return gfx.New(1, 1).NRGBA
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := gfx.New(w, h)
	dst.Blit(src, 0, pose.BobPx, 1)
	return dst.NRGBA
}

func (r *Renderer) ensureFrames() {
	if r.day != nil && r.frameScale == r.scale {
		return
	}
	r.day = map[string]*image.NRGBA{}
	r.night = nil
	r.frameScale = r.scale
	nightSrc := map[string]*image.NRGBA{}
	if r.skin.chicken != nil {
		r.night = map[string]*image.NRGBA{}
		for name, img := range r.skin.images {
			if img == nil {
				continue
			}
			nightSrc[name] = stampPatch(img, r.skin.chicken, r.skin.chickenX, r.skin.chickenY)
		}
	}
	for name, img := range r.skin.images {
		if img == nil {
			continue
		}
		r.day[name] = scaleFrame(img, r.scale)
		if r.night != nil {
			r.night[name] = scaleFrame(nightSrc[name], r.scale)
		}
	}
}

func scaleFrame(img *image.NRGBA, scale float64) *image.NRGBA {
	if img == nil || scale == 1 {
		return img
	}
	w := int(math.Round(float64(img.Bounds().Dx()) * scale))
	h := int(math.Round(float64(img.Bounds().Dy()) * scale))
	return gfx.ScaleNRGBA(img, w, h)
}

func rightPaw(pose Pose) (x, y, squash float64) {
	kx, ky := pawPoint(PawRUpX, PawRUpY, PawRRestX, PawRRestY, PawRDownX, PawRDownY, pose.RightPaw)
	mx := PawMouseX + pose.MouseX*14
	my := PawMouseY + pose.MouseY*10
	x = lerp(kx, mx, pose.MouseMode)
	y = lerp(ky, my, pose.MouseMode)
	squash = lerp(pose.RightPaw, pose.MousePress, pose.MouseMode)
	return x, y, squash
}

func (r *Renderer) ensure() {
	key := fmt.Sprintf("%s|%.4f|%v", r.skin.ID, r.scale, r.skin.Colors)
	if r.cache.key == key {
		return
	}
	col := r.skin.Colors
	r.cache = layerCache{
		key:     key,
		desk:    paintLayer(r.scale, col, drawDesk),
		body:    paintLayer(r.scale, col, drawBody),
		earL:    paintLayer(r.scale, col, func(p *pen) { drawEar(p, EarLX, EarLY, -EarAng, false) }),
		earR:    paintLayer(r.scale, col, func(p *pen) { drawEar(p, EarRCenterX, EarLY, EarAng, true) }),
		head:    paintLayer(r.scale, col, drawHead),
		glasses: paintLayer(r.scale, col, drawGlasses),
		fore:    paintLayer(r.scale, col, drawForelock),
		hat:     paintLayer(r.scale, col, drawHat),
	}
}

func paintLayer(scale float64, col Colors, fn func(*pen)) *gfx.Sprite {
	w := int(math.Round(DesignW * scale))
	h := int(math.Round(DesignH * scale))
	c := gfx.New(w, h)
	fn(&pen{c: c, s: scale, col: col})
	return gfx.Crop(c.NRGBA)
}
