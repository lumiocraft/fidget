package popit

import "math"

// Skin is one colour style for the board.
type Skin struct {
	Key   string
	Name  string
	Blurb string
	Card  uint32
	Edge  uint32
	Bub   [3]uint32
	Pop   [3]uint32
}

// Skins are the colour styles, all original palettes.
var Skins = []Skin{
	{Key: "candy", Name: "Candy", Blurb: "pink, lilac and mint", Card: 0xFDF7FB, Edge: 0xEFDDEA,
		Bub: [3]uint32{0xFF9EC4, 0xC3B2FF, 0x8FE3C8}, Pop: [3]uint32{0xE07AA0, 0x9C8AD6, 0x6FBFA6}},
	{Key: "matcha", Name: "Matcha", Blurb: "green, cream and clay", Card: 0xF7FBF4, Edge: 0xDDEBD5,
		Bub: [3]uint32{0x9BD46B, 0xE8DCA8, 0xD99A72}, Pop: [3]uint32{0x6FA84A, 0xB8AC78, 0xA97250}},
	{Key: "grape", Name: "Grape", Blurb: "violet, plum and periwinkle", Card: 0xF9F7FF, Edge: 0xE2DCF5,
		Bub: [3]uint32{0xA98BFF, 0xE48FC8, 0x8FB6FF}, Pop: [3]uint32{0x7E62D6, 0xB569A0, 0x6289D6}},
	{Key: "mono", Name: "Mono", Blurb: "quiet greys, for a tidy desktop", Card: 0xFAFAFA, Edge: 0xE2E2E2,
		Bub: [3]uint32{0xC9C9C9, 0xB4B4B4, 0xDEDEDE}, Pop: [3]uint32{0x8C8C8C, 0x7A7A7A, 0xA6A6A6}},
}

// Draw paints the card, the bubbles and any confetti.
func Draw(c *Canvas, s Skin, p Pose, cx, cy, size float64) {
	w, h := float64(c.W), float64(c.H)
	c.RoundRect(1, 1, w-1, h-1, 18, RGB(s.Edge))
	c.RoundRect(3, 3, w-3, h-3, 16, RGB(s.Card))

	l := LayoutFor(c.W, c.H)
	for _, b := range p.Bubbles {
		cen := l.Center(b.Row, b.Col)
		if !b.Popped {
			base := RGB(s.Bub[b.Hue%3])
			c.Circle(cen.X, cen.Y+1.5, l.Radius, base.WithA(0.95))
			c.Circle(cen.X-l.Radius*0.22, cen.Y-l.Radius*0.28, l.Radius*0.34, RGB(0xFFFFFF).WithA(0.55))
			c.Ring(cen.X, cen.Y, l.Radius, l.Radius, 1.4, base.WithA(0.55))
			continue
		}
		k := math.Min(1, b.Pop)
		dim := RGB(s.Pop[b.Hue%3])
		c.Circle(cen.X, cen.Y, l.Radius*(0.92-0.1*k), dim.WithA(0.22))
		c.Ring(cen.X, cen.Y, l.Radius*0.86, l.Radius*0.86, 1.6, dim.WithA(0.75))
		c.Ring(cen.X, cen.Y, l.Radius*0.62, l.Radius*0.62, 1.1, dim.WithA(0.35*(1-k)))
	}
	for _, f := range p.Confetti {
		k := f.Age / f.Life
		if k < 0 || k > 1 {
			continue
		}
		col := RGB(s.Bub[f.Hue%3]).WithA(1 - k)
		sz := 4.2 * (1 - 0.5*k)
		c.RoundRect(f.X-sz, f.Y-sz*0.7, f.X+sz, f.Y+sz*0.7, 1.6, col)
	}
}
