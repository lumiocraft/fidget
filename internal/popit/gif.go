package popit

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"sort"
)

// Frame renders one demo frame of the board on a light desktop.
func Frame(m *Model, w, h int, cursor *Point) *image.NRGBA {
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xF5F1E8), func(x, y float64) bool { return true })
	c.RoundRect(18, 18, float64(w)-18, float64(h)-18, 22, RGB(0xE8E2D5))
	sub := NewCanvas(w-36, h-36, 3)
	Draw(sub, Skins[m.Skin], m.Pose(Point{}, 100), 0, 0, 100)
	blit(c, sub.Downsample(), 18, 18)
	if cursor != nil {
		drawCursor(c, cursor.X, cursor.Y, 14)
	}
	return c.Downsample()
}

// topPalette returns the n most frequent opaque colours across the frames.
func topPalette(frames []*image.NRGBA, n int) color.Palette {
	counts := map[color.RGBA]int{}
	for _, f := range frames {
		for i := 0; i+3 < len(f.Pix); i += 4 {
			a := int(f.Pix[i+3])
			r := uint8(int(f.Pix[i]) * a / 255)
			g := uint8(int(f.Pix[i+1]) * a / 255)
			b := uint8(int(f.Pix[i+2]) * a / 255)
			counts[color.RGBA{r, g, b, 255}]++
		}
	}
	type kv struct {
		c color.RGBA
		n int
	}
	all := make([]kv, 0, len(counts))
	for c, k := range counts {
		all = append(all, kv{c, k})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].n > all[j].n })
	if len(all) > n {
		all = all[:n]
	}
	pal := make(color.Palette, 0, len(all))
	for _, e := range all {
		pal = append(pal, e.c)
	}
	return pal
}

// WriteDemoGIF renders the README clip: the board gets popped in order, then
// clears with confetti and comes back.
func WriteDemoGIF(path string, skinIndex int) error {
	const (
		w   = 340
		h   = 300
		fps = 20
	)
	m := NewModel(7)
	m.Skin = skinIndex
	cw, ch := w-36, h-36
	l := LayoutFor(cw, ch)

	var rgbaFrames []*image.NRGBA
	total := 6.4
	dt := 1.0 / fps
	order := []struct{ r, c int }{
		{0, 0}, {0, 1}, {0, 2}, {0, 3}, {0, 4},
		{1, 4}, {1, 3}, {1, 2}, {1, 1}, {1, 0},
		{2, 0}, {2, 1}, {2, 2}, {2, 3}, {2, 4},
		{3, 4}, {3, 3}, {3, 2}, {3, 1}, {3, 0},
	}
	next := 0
	start := 0.3
	step := 0.17
	cursor := l.Center(0, 0)

	for f := 0; f < int(total*fps); f++ {
		t := float64(f) * dt
		in := Input{Cursor: cursor, CanvasW: cw, CanvasH: ch}
		if next < len(order) && t >= start+float64(next)*step {
			o := order[next]
			cursor = l.Center(o.r, o.c)
			in.Cursor = cursor
			in.Click = true
			next++
		}
		m.Update(dt, in)
		rgbaFrames = append(rgbaFrames, Frame(m, w, h, &cursor))
	}

	// Exact-colour palette: the 255 most frequent real colours across all
	// frames, so nothing snaps to a colour the renderer never produced.
	pal := topPalette(rgbaFrames, 255)
	var frames []*image.Paletted
	for _, img := range rgbaFrames {
		p := image.NewPaletted(img.Bounds(), pal)
		draw.FloydSteinberg.Draw(p, p.Bounds(), img, image.Point{})
		frames = append(frames, p)
	}

	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	delays := make([]int, len(frames))
	for i := range delays {
		delays[i] = 100 / fps
	}
	return gif.EncodeAll(fh, &gif.GIF{
		Image:     frames,
		Delay:     delays,
		LoopCount: 0,
		Config:    image.Config{ColorModel: color.Palette(pal), Width: w, Height: h},
	})
}

// WriteSheet renders every colour style in one row.
func WriteSheet(path string) error {
	cell := 200
	w := cell * len(Skins)
	h := 180
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xFFFFFF), func(x, y float64) bool { return true })
	for i, s := range Skins {
		sub := NewCanvas(cell-20, h-20, 3)
		m := NewModel(int64(i + 1))
		m.Skin = i
		Draw(sub, s, m.Pose(Point{}, 100), 0, 0, 100)
		blit(c, sub.Downsample(), i*cell+10, 10)
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	return png.Encode(fh, c.Downsample())
}

func blit(c *Canvas, img *image.NRGBA, ox, oy int) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			o := img.PixOffset(x, y)
			a := float64(img.Pix[o+3]) / 255
			if a == 0 {
				continue
			}
			col := Color{R: float64(img.Pix[o]) / 255, G: float64(img.Pix[o+1]) / 255, B: float64(img.Pix[o+2]) / 255, A: a}
			ss := c.SS
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := (ox+x)*ss + sx
					py := (oy+y)*ss + sy
					if px < 0 || py < 0 || px >= c.W*ss || py >= c.H*ss {
						continue
					}
					c.blendAt(px, py, col, 1)
				}
			}
		}
	}
}

func drawCursor(c *Canvas, x, y, s float64) {
	outline := RGB(0x1E1A18)
	white := RGB(0xFFFFFF)
	pts := []Point{
		{x, y}, {x, y + s*1.05}, {x + s*0.28, y + s*0.80}, {x + s*0.46, y + s*1.18},
		{x + s*0.62, y + s*1.10}, {x + s*0.44, y + s*0.72}, {x + s*0.78, y + s*0.69},
	}
	c.Poly(pts, outline)
	inner := make([]Point, len(pts))
	for i, p := range pts {
		inner[i] = Point{x + (p.X-x)*0.74 + s*0.13, y + (p.Y-y)*0.74 + s*0.10}
	}
	c.Poly(inner, white)
}
