package pet

import "testing"

func TestTypingAlternatesAndHolds(t *testing.T) {
	a := NewAnim()
	if a.StateName() != "idle" {
		t.Fatalf("start %s", a.StateName())
	}
	left := a.Step(Input{DT: 0.05, KeyEdges: 1})
	if a.StateName() != "typing" || left.Frame != FrameLeft {
		t.Fatalf("first slap = %s %s", a.StateName(), left.Frame)
	}
	held := a.Step(Input{DT: 0.05})
	if held.Frame != FrameLeft {
		t.Fatalf("paw should stay down for 120ms, got %s", held.Frame)
	}
	right := a.Step(Input{DT: 0.05, KeyEdges: 1})
	if right.Frame != FrameRight {
		t.Fatalf("second slap = %s", right.Frame)
	}
}

func TestTypingReturnsToIdle(t *testing.T) {
	a := NewAnim()
	a.Step(Input{DT: 0.05, KeyEdges: 1})
	var last Pose
	for i := 0; i < 8; i++ {
		last = a.Step(Input{DT: 0.05})
	}
	if a.StateName() != "idle" || (last.Frame != FrameIdle && last.Frame != FrameBlink) {
		t.Fatalf("after pause %s %s", a.StateName(), last.Frame)
	}
}

func TestMouseThenKey(t *testing.T) {
	a := NewAnim()
	a.Step(Input{DT: 0.05})
	a.Step(Input{DT: 0.05})
	a.Step(Input{DT: 0.05})
	p := a.Step(Input{DT: 0.05, MouseDX: 12, MouseDY: -4})
	if a.StateName() != "mouse" || p.Frame != FrameMouse {
		t.Fatalf("mouse = %s %s", a.StateName(), p.Frame)
	}
	click := a.Step(Input{DT: 0.05, MouseDown: true})
	if click.Frame != FrameMouse {
		t.Fatalf("click frame %s", click.Frame)
	}
	back := a.Step(Input{DT: 0.05, KeyEdges: 1})
	if a.StateName() != "typing" || (back.Frame != FrameLeft && back.Frame != FrameRight) {
		t.Fatalf("key should win, got %s %s", a.StateName(), back.Frame)
	}
}

func TestBlinkWhileIdle(t *testing.T) {
	a := NewAnim()
	saw := false
	for i := 0; i < 20; i++ {
		p := a.Step(Input{DT: 0.05})
		if p.Frame == FrameBlink {
			saw = true
			break
		}
	}
	if !saw {
		t.Fatal("expected a blink")
	}
}

func TestBreathBobIsTiny(t *testing.T) {
	a := NewAnim()
	p0 := a.Step(Input{DT: 0.05})
	var p1 Pose
	for i := 0; i < 14; i++ {
		p1 = a.Step(Input{DT: 0.05})
	}
	if p0.BobPx == p1.BobPx && p0.BobPx == 0 && p1.BobPx == 0 {
		t.Fatal("bob should move")
	}
	if p0.BobPx > 2 || p0.BobPx < -2 || p1.BobPx > 2 || p1.BobPx < -2 {
		t.Fatalf("bob too big: %d %d", p0.BobPx, p1.BobPx)
	}
}
