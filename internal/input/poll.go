// Package input tracks system-wide key edges and mouse deltas.
// The Windows overlay feeds it live state; tests feed a fake keyboard.
package input

import "math"

// Keys the pet treats as typing. Mouse buttons and bare modifiers are absent
// so moving the pointer or holding Shift alone does not slap the keyboard.
var TypingVKs = []int{
	0x08, 0x09, 0x0D, 0x20, // back, tab, enter, space
	0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, 0x28, // nav + arrows
	0x2E, // delete
	0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39,
	0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4A,
	0x4B, 0x4C, 0x4D, 0x4E, 0x4F, 0x50, 0x51, 0x52, 0x53, 0x54,
	0x55, 0x56, 0x57, 0x58, 0x59, 0x5A,
	0x60, 0x61, 0x62, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, // numpad
	0x6A, 0x6B, 0x6D, 0x6E, 0x6F,
	0xBA, 0xBB, 0xBC, 0xBD, 0xBE, 0xBF, 0xC0,
	0xDB, 0xDC, 0xDD, 0xDE, 0xE2,
}

// Poller reports how many watched keys transitioned to down since the last call.
type Poller struct {
	prev map[int]bool
	keys []int
}

// NewPoller watches the standard typing virtual keys.
func NewPoller() *Poller {
	return &Poller{prev: map[int]bool{}, keys: TypingVKs}
}

// Edges counts key-down edges. down reports whether a virtual key is currently held.
func (p *Poller) Edges(down func(vk int) bool) int {
	if p.prev == nil {
		p.prev = map[int]bool{}
	}
	n := 0
	for _, vk := range p.keys {
		held := down(vk)
		if held && !p.prev[vk] {
			n++
		}
		p.prev[vk] = held
	}
	return n
}

// Mouse tracks cursor deltas. The first sample establishes a baseline and
// reports no movement, so the pet does not jump when the overlay starts.
type Mouse struct {
	ready bool
	x, y  int
}

// Delta returns how far the cursor moved since the previous sample.
func (m *Mouse) Delta(x, y int) (dx, dy int) {
	if !m.ready {
		m.ready = true
		m.x, m.y = x, y
		return 0, 0
	}
	dx, dy = x-m.x, y-m.y
	m.x, m.y = x, y
	return dx, dy
}

// AsyncDown reports whether a GetAsyncKeyState result means the key is held.
// Bit 15 (0x8000) is the current state. Bit 0 is only "pressed since last call"
// and must not be treated as held. The Win32 return is a SHORT, so mask to 16 bits
// before testing; the upper bits of a uintptr are not part of the key state.
func AsyncDown(ret uintptr) bool {
	return uint16(ret)&0x8000 != 0
}

// Moved reports whether a delta is large enough to leave idle for the mouse pose.
func Moved(dx, dy int) bool {
	return math.Hypot(float64(dx), float64(dy)) >= 3
}
