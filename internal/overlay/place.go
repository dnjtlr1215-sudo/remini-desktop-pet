package overlay

// Rect is a screen rectangle in pixels. Right and Bottom are exclusive,
// matching RECT from SystemParametersInfo(SPI_GETWORKAREA).
type Rect struct {
	Left, Top, Right, Bottom int
}

// ClampVisible keeps the window on the work area. A negative or minimized
// position (-32000) is a saved coordinate that must not hide the pet, so it
// is replaced with the bottom-right of the work area.
func ClampVisible(x, y, w, h int, work Rect) (int, int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	defX := work.Right - w - 32
	defY := work.Bottom - h - 48
	if defX < work.Left {
		defX = work.Left
	}
	if defY < work.Top {
		defY = work.Top
	}
	if x < 0 || y < 0 {
		return defX, defY
	}
	overlapW := min(x+w, work.Right) - max(x, work.Left)
	overlapH := min(y+h, work.Bottom) - max(y, work.Top)
	if overlapW < 64 || overlapH < 64 {
		return defX, defY
	}
	if x < work.Left {
		x = work.Left
	}
	if y < work.Top {
		y = work.Top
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
