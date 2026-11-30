package popit

import "testing"

func TestBoardStartsFull(t *testing.T) {
	m := NewModel(1)
	if got := m.Remaining(); got != 20 {
		t.Fatalf("want 20 bubbles, got %d", got)
	}
}

func TestPopUnderCursor(t *testing.T) {
	m := NewModel(2)
	l := LayoutFor(400, 320)
	c := l.Center(1, 2)
	if !m.Pop(c, 400, 320) {
		t.Fatal("pop at a bubble centre failed")
	}
	if m.Remaining() != 19 {
		t.Fatalf("want 19 left, got %d", m.Remaining())
	}
	if m.Pop(Point{X: 1, Y: 1}, 400, 320) {
		t.Fatal("popped a bubble from empty space")
	}
}

func TestClearThrowsConfettiAndResets(t *testing.T) {
	m := NewModel(3)
	l := LayoutFor(400, 320)
	for r := 0; r < l.Rows; r++ {
		for c := 0; c < l.Cols; c++ {
			m.Pop(l.Center(r, c), 400, 320)
		}
	}
	if m.Remaining() != 0 {
		t.Fatalf("board not cleared: %d left", m.Remaining())
	}
	m.Update(1.0/30, Input{CanvasW: 400, CanvasH: 320})
	p := m.Pose(Point{}, 100)
	if len(p.Confetti) == 0 {
		t.Fatal("clearing threw no confetti")
	}
	for i := 0; i < 120; i++ {
		m.Update(1.0/30, Input{CanvasW: 400, CanvasH: 320})
	}
	if m.Remaining() != 20 {
		t.Fatalf("board did not reset: %d left", m.Remaining())
	}
}
