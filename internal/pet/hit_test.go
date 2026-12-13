package pet

import "image"

import "testing"

func TestHitMaskCoversEveryPose(t *testing.T) {
	chars, err := BuiltinCharacters()
	if err != nil {
		t.Fatal(err)
	}
	names := []string{FrameIdle, FrameLeft, FrameRight, FrameMouse, FrameBlink}
	raisedOutsideIdle := 0
	for _, skin := range chars {
		r := NewRenderer(skin, 1)
		frames := r.HitFrames()
		if len(frames) < len(names)*2 {
			t.Fatalf("%s hit frames = %d, want morning and evening", skin.ID, len(frames))
		}
		mask := HitMask(frames, 32, 2)
		w, h := frames[0].Bounds().Dx(), frames[0].Bounds().Dy()
		if len(mask) != w*h {
			t.Fatalf("%s mask size %d", skin.ID, len(mask))
		}
		for _, bob := range []int{-2, 0, 2} {
			for _, chicken := range []bool{false, true} {
				r.SetChicken(chicken)
				for _, name := range names {
					img := r.Render(Pose{Frame: name, BobPx: bob})
					if n := opaqueOutside(img, mask, 32); n != 0 {
						t.Fatalf("%s %s chicken=%v bob=%d has %d pixels outside the hit region", skin.ID, name, chicken, bob, n)
					}
				}
			}
		}
		r.SetChicken(false)
		idle := r.Render(Pose{Frame: FrameIdle})
		left := r.Render(Pose{Frame: FrameLeft})
		idleOnly := HitMask([]*image.NRGBA{idle}, 32, 0)
		raisedOutsideIdle += opaqueOutside(left, idleOnly, 32)
	}
	if raisedOutsideIdle == 0 {
		t.Fatal("raised paws fit inside the idle silhouette; the clip bug would be invisible")
	}
}

func opaqueOutside(img *image.NRGBA, mask []byte, thresh uint8) int {
	b := img.Bounds()
	w := b.Dx()
	n := 0
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < w; x++ {
			if img.NRGBAAt(x, y).A < thresh {
				continue
			}
			i := y*w + x
			if i >= len(mask) || mask[i] == 0 {
				n++
			}
		}
	}
	return n
}
