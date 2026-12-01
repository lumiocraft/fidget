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
	{Key: "candy", Name: "Candy", Blurb: "pink, peach and leaf", Card: 0xFDF7F4, Edge: 0xEFDED3,
		Bub: [3]uint32{0xFF9EC4, 0xF5B98A, 0xA8D49B}, Pop: [3]uint32{0xE07AA0, 0xD69A62, 0x7FB073}},
	{Key: "matcha", Name: "Matcha", Blurb: "green, cream and clay", Card: 0xF7FBF4, Edge: 0xDDEBD5,
		Bub: [3]uint32{0x9BD46B, 0xE8DCA8, 0xD99A72}, Pop: [3]uint32{0x6FA84A, 0xB8AC78, 0xA97250}},
	{Key: "spice", Name: "Spice", Blurb: "coral, amber and clay", Card: 0xFBF6F0, Edge: 0xEBD9C8,
		Bub: [3]uint32{0xF0997A, 0xFFC94D, 0xD99A72}, Pop: [3]uint32{0xC9734F, 0xD9A03A, 0xA97250}},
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
		card := RGB(s.Card)
		if !b.Popped {
			base := RGB(s.Bub[b.Hue%3])
			c.Circle(cen.X, cen.Y+1.5, l.Radius, base)
			c.Circle(cen.X-l.Radius*0.22, cen.Y-l.Radius*0.28, l.Radius*0.34, Mix(base, RGB(0xFFFFFF), 0.55))
			c.Ring(cen.X, cen.Y, l.Radius, l.Radius, 1.4, Mix(base, card, 0.45))
			continue
		}
		k := math.Min(1, b.Pop)
		dim := RGB(s.Pop[b.Hue%3])
		c.Circle(cen.X, cen.Y, l.Radius*(0.92-0.1*k), Mix(dim, card, 0.78))
		c.Ring(cen.X, cen.Y, l.Radius*0.86, l.Radius*0.86, 1.6, Mix(dim, card, 0.25))
		c.Ring(cen.X, cen.Y, l.Radius*0.62, l.Radius*0.62, 1.1, Mix(dim, card, 1-0.35*(1-k)))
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
