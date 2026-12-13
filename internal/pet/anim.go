package pet

import "math"

const (
	stateIdle = iota
	stateTyping
	stateMouse

	pawHold        = 0.12
	blinkDuration  = 0.15
	mouseQuietTime = 0.40
)

// Input is one tick of global keyboard and mouse activity.
type Input struct {
	DT        float64
	KeyEdges  int
	MouseDX   float64
	MouseDY   float64
	MouseDown bool
}

// Anim picks idle, blink, left, right, or mouse. It does not touch Win32.
type Anim struct {
	T          float64
	state      int
	sinceKey   float64
	sinceMouse float64
	hold       float64
	nextPaw    int
	paw        string
	blinkIn    float64
	blinkAge   float64
	breath     float64
}

// NewAnim starts at rest. The first blink is soon so a short demo shows one.
func NewAnim() *Anim {
	return &Anim{
		state:    stateIdle,
		paw:      FrameLeft,
		blinkIn:  0.40,
		blinkAge: -1,
	}
}

// StateName is "idle", "typing", or "mouse".
func (a *Anim) StateName() string {
	switch a.state {
	case stateTyping:
		return "typing"
	case stateMouse:
		return "mouse"
	default:
		return "idle"
	}
}

// Step advances the machine. A key always wins over the mouse. Each slap is
// held for about 120ms so fast typing still reads as alternating paws.
func (a *Anim) Step(in Input) Pose {
	dt := in.DT
	if dt < 0 {
		dt = 0
	}
	if dt > 0.05 {
		dt = 0.05
	}
	a.T += dt
	a.breath += dt

	if in.KeyEdges > 0 {
		a.state = stateTyping
		a.sinceKey = 0
		a.hold = pawHold
		n := in.KeyEdges
		if n > 4 {
			n = 4
		}
		for i := 0; i < n; i++ {
			if a.nextPaw == 0 {
				a.paw = FrameLeft
				a.nextPaw = 1
			} else {
				a.paw = FrameRight
				a.nextPaw = 0
			}
		}
	} else {
		a.sinceKey += dt
		if a.hold > 0 {
			a.hold -= dt
		}
	}

	mag := math.Hypot(in.MouseDX, in.MouseDY)
	if (mag >= 3 || in.MouseDown) && a.sinceKey > pawHold {
		a.state = stateMouse
		a.sinceMouse = 0
	} else {
		a.sinceMouse += dt
	}

	if a.state == stateTyping && a.hold <= 0 && a.sinceKey > pawHold {
		if in.MouseDown || a.sinceMouse < 0.2 {
			a.state = stateMouse
		} else {
			a.state = stateIdle
		}
	}
	if a.state == stateMouse && !in.MouseDown && a.sinceMouse > mouseQuietTime && a.sinceKey > pawHold {
		a.state = stateIdle
	}

	frame := FrameIdle
	switch a.state {
	case stateTyping:
		frame = a.paw
		if frame == "" {
			frame = FrameLeft
		}
	case stateMouse:
		frame = FrameMouse
	default:
		frame = a.idleFrame(dt)
	}
	return Pose{
		Frame: frame,
		BobPx: int(math.Round(math.Sin(a.breath*2.2) * 1.5)),
	}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (a *Anim) idleFrame(dt float64) string {
	if a.blinkAge >= 0 {
		a.blinkAge += dt
		if a.blinkAge < blinkDuration {
			return FrameBlink
		}
		a.blinkAge = -1
		return FrameIdle
	}
	a.blinkIn -= dt
	if a.blinkIn <= 0 {
		a.blinkAge = 0
		a.blinkIn = 3.2 + math.Mod(a.T*1.3, 1.8)
		return FrameBlink
	}
	return FrameIdle
}
