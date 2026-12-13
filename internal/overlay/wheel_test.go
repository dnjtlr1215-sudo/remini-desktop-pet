package overlay

import (
	"os"
	"testing"
)

func TestWheelDetents(t *testing.T) {
	var w Wheel
	if s := w.Steps(120); s != 1 {
		t.Fatalf("up detent = %d", s)
	}
	if s := w.Steps(-120); s != -1 {
		t.Fatalf("down detent = %d", s)
	}
	if s := w.Steps(240); s != 2 {
		t.Fatalf("two detents = %d", s)
	}
	// Three small ticks make one detent, leftover is remembered.
	if w.Steps(40) != 0 || w.Steps(40) != 0 {
		t.Fatal("partial ticks should wait")
	}
	if s := w.Steps(40); s != 1 {
		t.Fatalf("third partial = %d", s)
	}
	if w.Acc != 0 {
		t.Fatalf("accumulator leftover %d", w.Acc)
	}
}

func TestApplyWheelClamps(t *testing.T) {
	if got := ApplyWheel(1, 1); got != 1.05 {
		t.Fatalf("up = %v", got)
	}
	if got := ApplyWheel(1, -1); got != 0.95 {
		t.Fatalf("down = %v", got)
	}
	if got := ApplyWheel(0.25, -3); got != 0.25 {
		t.Fatalf("min = %v", got)
	}
	if got := ApplyWheel(2, 4); got != 2 {
		t.Fatalf("max = %v", got)
	}
	if got := ApplyWheel(0.10, 0); got != 0.25 {
		t.Fatalf("below range = %v", got)
	}
	if got := ApplyWheel(3, 0); got != 2 {
		t.Fatalf("above range = %v", got)
	}
	// 55% is a real wheel stop and must not snap to a preset.
	if got := ApplyWheel(0.55, 1); got != 0.60 {
		t.Fatalf("55%% + one detent = %v", got)
	}
}

func TestAnchorBottomCenter(t *testing.T) {
	x, y := AnchorBottomCenter(100, 200, 200, 100, 300, 150)
	if x != 50 || y != 150 {
		t.Fatalf("anchor = %d,%d", x, y)
	}
	// Bottom-center of the old and new windows is the same point.
	oldCX, oldBottom := 100+200/2, 200+100
	newCX, newBottom := x+300/2, y+150
	if oldCX != newCX || oldBottom != newBottom {
		t.Fatalf("center moved from %d,%d to %d,%d", oldCX, oldBottom, newCX, newBottom)
	}
}

func TestFitWorkAreaKeepsDeskVisible(t *testing.T) {
	work := Rect{Left: 0, Top: 0, Right: 800, Bottom: 600}
	x, y := FitWorkArea(-40, 500, 200, 150, work)
	if x != 0 || y != 450 {
		t.Fatalf("fit = %d,%d", x, y)
	}
	x, y = FitWorkArea(100, 100, 200, 150, work)
	if x != 100 || y != 100 {
		t.Fatalf("already visible moved to %d,%d", x, y)
	}
}

func TestCustomScalePersists(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/yam-pet-config.json"
	cfg := DefaultConfig()
	cfg.Scale = 0.55
	cfg.ScalePercent = 55
	cfg.X, cfg.Y = 10, 20
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatal(err)
	}
	got := LoadConfig(path)
	if got.ScalePercent != 55 || got.Scale != 0.55 {
		t.Fatalf("custom scale lost: %+v", got)
	}
	// An older file that only stored a preset float still loads.
	if err := os.WriteFile(path, []byte(`{"scale":1.3,"skin":"jota"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	legacy := LoadConfig(path)
	if legacy.ScalePercent != 130 || legacy.Scale != 1.3 || legacy.Skin != "jota" {
		t.Fatalf("legacy scale: %+v", legacy)
	}
	if err := os.WriteFile(path, []byte(`{"scale":0.1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	low := LoadConfig(path)
	if low.ScalePercent != 25 || low.Scale != 0.25 {
		t.Fatalf("low clamp: %+v", low)
	}
	if err := os.WriteFile(path, []byte(`{"scale":3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	high := LoadConfig(path)
	if high.ScalePercent != 200 || high.Scale != 2 {
		t.Fatalf("high clamp: %+v", high)
	}
}
