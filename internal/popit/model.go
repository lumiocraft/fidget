package popit

import (
	"math"
	"math/rand"
)

// Input is one tick of the outside world, in canvas pixels.
type Input struct {
	Cursor  Point
	Click   bool
	CanvasW int
	CanvasH int
}

// Bubble is one pop-it bubble.
type Bubble struct {
	Row, Col int
	Popped   bool
	Pop      float64 // 0..1 animation, 1 is fully popped
	Hue      int
}

// Confetti is one piece of paper thrown up when the board is cleared.
type Confetti struct {
	X, Y, VX, VY float64
	Age, Life    float64
	Hue          int
}

// Pose is one frame ready to draw.
type Pose struct {
	T        float64
	Bubbles  []Bubble
	Confetti []Confetti
	Cleared  bool
	ClearT   float64
}

// Layout is where the grid sits inside a canvas.
type Layout struct {
	Cols, Rows int
	Cell       float64
	Radius     float64
	Origin     Point
}

// Grid describes the board.
func LayoutFor(w, h int) Layout {
	const cols, rows = 5, 4
	pad := 26.0
	cw := (float64(w) - pad*2) / cols
	ch := (float64(h) - pad*2) / rows
	cell := math.Min(cw, ch)
	rad := cell * 0.40
	ox := (float64(w) - cell*cols) / 2
	oy := (float64(h) - cell*rows) / 2
	return Layout{Cols: cols, Rows: rows, Cell: cell, Radius: rad, Origin: Point{X: ox, Y: oy}}
}

// Center is the middle of a bubble.
func (l Layout) Center(row, col int) Point {
	return Point{
		X: l.Origin.X + (float64(col)+0.5)*l.Cell,
		Y: l.Origin.Y + (float64(row)+0.5)*l.Cell,
	}
}

// Model is the board and its animation state. No Windows code lives here.
type Model struct {
	Skin     int
	Pos      Point
	t        float64
	bubbles  []Bubble
	confetti []Confetti
	clearT   float64
	rnd      *rand.Rand
}

// NewModel builds a fresh board.
func NewModel(seed int64) *Model {
	m := &Model{rnd: rand.New(rand.NewSource(seed))}
	m.Reset()
	return m
}

// Reset puts every bubble back.
func (m *Model) Reset() {
	l := LayoutFor(400, 320)
	m.bubbles = m.bubbles[:0]
	for r := 0; r < l.Rows; r++ {
		for c := 0; c < l.Cols; c++ {
			m.bubbles = append(m.bubbles, Bubble{Row: r, Col: c, Hue: (r + c) % 3})
		}
	}
	m.clearT = 0
}

// Remaining is how many bubbles are still unpopped.
func (m *Model) Remaining() int {
	n := 0
	for _, b := range m.bubbles {
		if !b.Popped {
			n++
		}
	}
	return n
}

// Pop pops the bubble under the cursor if there is one.
func (m *Model) Pop(p Point, w, h int) bool {
	l := LayoutFor(w, h)
	for i := range m.bubbles {
		b := &m.bubbles[i]
		if b.Popped {
			continue
		}
		c := l.Center(b.Row, b.Col)
		if math.Hypot(p.X-c.X, p.Y-c.Y) <= l.Radius*1.15 {
			b.Popped = true
			b.Pop = 0.0001
			return true
		}
	}
	return false
}

// Update advances the animation.
func (m *Model) Update(dt float64, in Input) {
	if dt <= 0 {
		return
	}
	if dt > 0.1 {
		dt = 0.1
	}
	m.t += dt
	if in.Click && m.clearT == 0 {
		m.Pop(in.Cursor, in.CanvasW, in.CanvasH)
	}
	for i := range m.bubbles {
		b := &m.bubbles[i]
		if b.Popped && b.Pop < 1 {
			b.Pop += dt * 5.5
			if b.Pop > 1 {
				b.Pop = 1
			}
		}
	}
	if m.Remaining() == 0 && m.clearT == 0 {
		m.clearT = 0.0001
		m.throwConfetti(in.CanvasW, in.CanvasH)
	}
	if m.clearT > 0 {
		m.clearT += dt
		if m.clearT > 1.1 {
			m.Reset()
		}
	}
	keep := m.confetti[:0]
	for _, c := range m.confetti {
		c.Age += dt
		if c.Age >= c.Life {
			continue
		}
		c.VY += 420 * dt
		c.X += c.VX * dt
		c.Y += c.VY * dt
		keep = append(keep, c)
	}
	m.confetti = keep
}

func (m *Model) throwConfetti(w, h int) {
	if w <= 0 {
		w = 400
	}
	if h <= 0 {
		h = 320
	}
	for i := 0; i < 46; i++ {
		m.confetti = append(m.confetti, Confetti{
			X:    float64(w)/2 + (m.rnd.Float64()-0.5)*float64(w)*0.6,
			Y:    float64(h) / 2,
			VX:   (m.rnd.Float64() - 0.5) * 260,
			VY:   -160 - m.rnd.Float64()*260,
			Life: 0.9 + m.rnd.Float64()*0.7,
			Hue:  m.rnd.Intn(3),
		})
	}
}

// Pose builds the frame to draw.
func (m *Model) Pose(cursor Point, size float64) Pose {
	return Pose{T: m.t, Bubbles: m.bubbles, Confetti: m.confetti, Cleared: m.clearT > 0, ClearT: m.clearT}
}

// Rect is a screen rectangle in pixels.
type Rect struct{ X, Y, W, H float64 }
