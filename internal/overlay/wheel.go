package overlay

import "math"

const (
	wheelDeltaUnit = 120
	scaleStepPct   = 5
	minScalePct    = 25
	maxScalePct    = 200
)

// Wheel accumulates high-resolution wheel deltas into whole detents.
type Wheel struct {
	Acc int
}

// Steps turns a raw wheel delta into detents of 120. Leftover units are kept
// so a trackpad that sends smaller ticks still lands on the same 5% steps.
func (w *Wheel) Steps(delta int) int {
	w.Acc += delta
	steps := w.Acc / wheelDeltaUnit
	w.Acc -= steps * wheelDeltaUnit
	return steps
}

// ScalePercent rounds a scale factor to the nearest percent and clamps it.
func ScalePercent(scale float64) int {
	pct := int(math.Round(scale * 100))
	if pct < minScalePct {
		return minScalePct
	}
	if pct > maxScalePct {
		return maxScalePct
	}
	return pct
}

// ApplyWheel moves the scale by 5% per detent and clamps it to 25%–200%.
func ApplyWheel(scale float64, steps int) float64 {
	pct := ScalePercent(scale) + steps*scaleStepPct
	if pct < minScalePct {
		pct = minScalePct
	}
	if pct > maxScalePct {
		pct = maxScalePct
	}
	return float64(pct) / 100
}

// AnchorBottomCenter keeps the bottom-center of the window fixed while the
// size changes, so the desk stays where the user put it.
func AnchorBottomCenter(x, y, w, h, nw, nh int) (int, int) {
	cx := x + w/2
	bottom := y + h
	return cx - nw/2, bottom - nh
}

// FitWorkArea nudges a window into the work area without teleporting it to
// the default corner. Growing past the screen edge slides just enough to fit.
func FitWorkArea(x, y, w, h int, work Rect) (int, int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if x+w > work.Right {
		x = work.Right - w
	}
	if y+h > work.Bottom {
		y = work.Bottom - h
	}
	if x < work.Left {
		x = work.Left
	}
	if y < work.Top {
		y = work.Top
	}
	return x, y
}
