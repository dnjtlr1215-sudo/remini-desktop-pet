package input

import "testing"

func TestEdgesIgnoreHoldAndMouseButtons(t *testing.T) {
	p := NewPoller()
	down := map[int]bool{}
	if n := p.Edges(func(vk int) bool { return down[vk] }); n != 0 {
		t.Fatalf("idle edges = %d", n)
	}
	down[0x41] = true // A
	down[0x01] = true // left mouse, not watched
	if n := p.Edges(func(vk int) bool { return down[vk] }); n != 1 {
		t.Fatalf("press edges = %d", n)
	}
	if n := p.Edges(func(vk int) bool { return down[vk] }); n != 0 {
		t.Fatalf("hold edges = %d", n)
	}
	down[0x41] = false
	down[0x20] = true
	if n := p.Edges(func(vk int) bool { return down[vk] }); n != 1 {
		t.Fatalf("space edges = %d", n)
	}
	for _, vk := range TypingVKs {
		if vk == 0x01 || vk == 0x02 || vk == 0x10 || vk == 0x11 || vk == 0x5B {
			t.Fatalf("vk %d should not be a typing key", vk)
		}
	}
}

func TestAsyncDownMasksToLowWord(t *testing.T) {
	if !AsyncDown(0x8000) || !AsyncDown(0x8001) {
		t.Fatal("high bit means down")
	}
	if AsyncDown(0x0001) || AsyncDown(0) {
		t.Fatal("bit 0 is not the held state")
	}
	// A sign-extended SHORT from the amd64 ABI still reports down.
	if !AsyncDown(uintptr(uint16(0x8000))) {
		t.Fatal("uint16 mask")
	}
	if AsyncDown(^uintptr(0) &^ 0x8000) {
		t.Fatal("high bits without bit 15 are not a key")
	}
}

func TestMouseDeltaBaseline(t *testing.T) {
	var m Mouse
	dx, dy := m.Delta(10, 10)
	if dx != 0 || dy != 0 {
		t.Fatalf("first sample = %d,%d", dx, dy)
	}
	dx, dy = m.Delta(18, 12)
	if dx != 8 || dy != 2 {
		t.Fatalf("delta = %d,%d", dx, dy)
	}
	if Moved(1, 1) {
		t.Fatal("tiny jitter should not count")
	}
	if !Moved(4, 0) {
		t.Fatal("real movement should count")
	}
}
