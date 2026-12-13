package overlay

import "testing"

func TestClampVisibleRejectsOffscreen(t *testing.T) {
	work := Rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	x, y := ClampVisible(-1, -1, 560, 585, work)
	if x < 0 || y < 0 || x+560 > 1920 || y+585 > 1080 {
		t.Fatalf("default %d,%d is off the work area", x, y)
	}
	// The classic minimized coordinate must not stick.
	x, y = ClampVisible(-32000, -32000, 560, 585, work)
	if x < 1000 || y < 300 {
		t.Fatalf("minimized coord stayed off screen: %d,%d", x, y)
	}
	x, y = ClampVisible(100, 80, 560, 585, work)
	if x != 100 || y != 80 {
		t.Fatalf("visible window moved: %d,%d", x, y)
	}
	x, y = ClampVisible(1800, 100, 560, 585, work)
	if x+560 > 1920 || x < 0 {
		t.Fatalf("right edge not pulled in: %d", x)
	}
}
