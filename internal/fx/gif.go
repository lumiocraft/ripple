package fx

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/png"
	"math"
	"os"
)

// Bar is a fake window title bar for the demo frames.
type Bar struct {
	X, Y, W, H float64
}

// Frame renders one demo frame with a fake window and an optional cursor.
func Frame(m *Model, w, h int, bars []Bar, cursor *Point) *image.NRGBA {
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xFFFFFF), func(x, y float64) bool { return true })
	for _, b := range bars {
		c.RoundRect(b.X, b.Y, b.X+b.W, b.Y+b.H, 8, RGB(0xE4E4E4))
		c.RoundRect(b.X, b.Y, b.X+b.W, b.Y+b.H*0.55, 8, RGB(0xEEEEEE))
		for i := 0; i < 3; i++ {
			c.Circle(b.X+14+float64(i)*11, b.Y+b.H*0.5, 3.2, RGB(0xBBBBBB))
		}
		c.RoundRect(b.X+24, b.Y+b.H+18, b.X+b.W-24, b.Y+b.H+52, 6, RGB(0xDDDDDD))
		c.RoundRect(b.X+24, b.Y+b.H+62, b.X+b.W-90, b.Y+b.H+80, 5, RGB(0xCCCCCC))
	}
	Draw(c, Skins[m.Skin], m.Pose(Point{}, 100), 0, 0, 100)
	if cursor != nil {
		drawCursor(c, cursor.X, cursor.Y, 15)
	}
	return c.Downsample()
}

// WriteDemoGIF renders the README clip: two clicks, each with its ring and
// sparks, on a quiet fake desktop.
func WriteDemoGIF(path string, skinIndex int) error {
	const (
		w   = 320
		h   = 240
		fps = 20
	)
	m := NewModel(4)
	m.Skin = skinIndex
	bar := Bar{X: 20, Y: 30, W: 280, H: 34}

	clicks := []struct {
		t float64
		x float64
		y float64
	}{{0.35, 232, 47}, {1.75, 96, 168}, {3.15, 190, 120}}

	var frames []*image.Paletted
	total := 4.8
	dt := 1.0 / fps
	next := 0
	cursor := Point{X: 232, Y: 47}

	for f := 0; f < int(total*fps); f++ {
		t := float64(f) * dt
		in := Input{Cursor: cursor, CanvasW: w, CanvasH: h}
		for next < len(clicks) && t >= clicks[next].t {
			c := clicks[next]
			cursor = Point{X: c.x, Y: c.y}
			in.Cursor = cursor
			in.Click = true
			next++
		}
		m.Update(dt, in)
		img := Frame(m, w, h, []Bar{bar}, &cursor)
		pal := image.NewPaletted(img.Bounds(), palette.Plan9)
		draw.FloydSteinberg.Draw(pal, pal.Bounds(), img, image.Point{})
		frames = append(frames, pal)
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
		Config:    image.Config{ColorModel: color.Palette(palette.Plan9), Width: w, Height: h},
	})
}

// WriteSheet renders every palette as a sample of rings.
func WriteSheet(path string) error {
	cell := 150
	w := cell * len(Skins)
	h := 150
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xFFFFFF), func(x, y float64) bool { return true })
	for i, s := range Skins {
		cx := float64(i*cell) + float64(cell)/2
		cy := float64(h) / 2
		for k := 0; k < 3; k++ {
			r := 18 + float64(k)*17
			c.Ring(cx, cy, r, r, 4.5-float64(k)*1.1, RGB(s.Rings[k]).WithA(0.85-float64(k)*0.2))
		}
		c.Circle(cx, cy, 6, RGB(s.Glow).WithA(0.8))
		for a := 0; a < 10; a++ {
			ang := float64(a) / 10 * 6.283
			r := 52.0
			c.Circle(cx+math.Cos(ang)*r, cy+math.Sin(ang)*r, 2.2, RGB(s.Spark[a%3]).WithA(0.9))
		}
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	return png.Encode(fh, c.Downsample())
}

func drawCursor(c *Canvas, x, y, s float64) {
	outline := RGB(0x1E1B2E).WithA(0.9)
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
