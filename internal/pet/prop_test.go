package pet

import (
	"image"
	"image/color"
	"testing"
)

func TestChickenSchedule(t *testing.T) {
	for hour := 0; hour < 18; hour++ {
		if ChickenActive(PropAuto, hour) {
			t.Fatalf("hour %d should keep the coffee mug", hour)
		}
	}
	for hour := 18; hour < 24; hour++ {
		if !ChickenActive(PropAuto, hour) {
			t.Fatalf("hour %d should show the chicken bucket", hour)
		}
	}
	if ChickenActive(PropCoffee, 20) || ChickenActive(PropCoffee, 23) || ChickenActive(PropCoffee, 0) {
		t.Fatal("coffee lock should ignore the clock")
	}
	if !ChickenActive(PropChicken, 9) || !ChickenActive(PropChicken, 0) || !ChickenActive(PropChicken, 18) {
		t.Fatal("chicken lock should ignore the clock")
	}
	if NormalizeProp("") != PropAuto || NormalizeProp("nope") != PropAuto {
		t.Fatal("unknown modes fall back to auto")
	}
	if ChickenActive("nope", 10) || !ChickenActive("nope", 18) {
		t.Fatal("unknown mode should follow the auto clock")
	}
}

func TestChickenPatchCoversMug(t *testing.T) {
	skin, err := BuiltinYam()
	if err != nil {
		t.Fatal(err)
	}
	if skin.chicken == nil {
		t.Fatal("yam is missing the chicken patch")
	}
	r := NewRenderer(skin, 1)
	r.SetChicken(false)
	day := r.Render(Pose{Frame: FrameIdle})
	r.SetChicken(true)
	night := r.Render(Pose{Frame: FrameIdle})
	x, y := skin.chickenX+skin.chicken.Bounds().Dx()/2, skin.chickenY+skin.chicken.Bounds().Dy()/2
	if day.NRGBAAt(x, y) == night.NRGBAAt(x, y) {
		t.Fatalf("patch did not change %d,%d: %+v", x, y, day.NRGBAAt(x, y))
	}
	red := countIf(night, skin.chickenX, skin.chickenY, skin.chickenX+skin.chicken.Bounds().Dx()-1, skin.chickenY+skin.chicken.Bounds().Dy()-1, isBucketRed)
	if red < 20 {
		t.Fatalf("chicken stripes are missing, red pixels %d", red)
	}
	// The face stays put. Only the mug changes.
	if !blockEqual(day, night, 180, 40, 120, 80) {
		t.Fatal("chicken patch moved the face")
	}
	plain := &Skin{
		ID:     "plain",
		Mode:   "frames",
		images: map[string]*image.NRGBA{FrameIdle: day},
	}
	pr := NewRenderer(plain, 1)
	pr.SetChicken(true)
	got := pr.Render(Pose{Frame: FrameIdle})
	if !imagesEqual(got, day) {
		t.Fatal("a skin without a patch should stay on the coffee art")
	}
}

func isBucketRed(c color.NRGBA) bool {
	return c.A > 200 && c.R > 180 && c.G < 90 && c.B < 90
}
