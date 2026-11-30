package fx

import "math"

// Skin is one colour style for the effects.
type Skin struct {
	Key   string
	Name  string
	Blurb string
	Rings [3]uint32
	Spark [3]uint32
	Glow  uint32
}

// Skins are the colour styles, all original palettes.
var Skins = []Skin{
	{
		Key:   "pastel",
		Name:  "Pastel",
		Blurb: "soft peach, lilac and mint",
		Rings: [3]uint32{0xFF9EC4, 0xB9A7FF, 0x8FE3C8},
		Spark: [3]uint32{0xFFC2D6, 0xD5C9FF, 0xB8F0DC},
		Glow:  0xFFD7E8,
	},
	{
		Key:   "neon",
		Name:  "Neon",
		Blurb: "cyan, magenta and lime on dark",
		Rings: [3]uint32{0x37F5FF, 0xFF4FD8, 0xA6FF3D},
		Spark: [3]uint32{0x9BFAFF, 0xFF9BE8, 0xD2FF8F},
		Glow:  0x5FF3FF,
	},
	{
		Key:   "ink",
		Name:  "Ink",
		Blurb: "quiet charcoal and slate",
		Rings: [3]uint32{0x3A4152, 0x5A6478, 0x8C97AD},
		Spark: [3]uint32{0x6B7488, 0x8C97AD, 0xB4BDCE},
		Glow:  0x9AA3B5,
	},
	{
		Key:   "ocean",
		Name:  "Ocean",
		Blurb: "teal, sky and sea glass",
		Rings: [3]uint32{0x2FD6C3, 0x5FB8FF, 0x9BE8D8},
		Spark: [3]uint32{0x8DF3E6, 0xA9D6FF, 0xC8F5EC},
		Glow:  0x6FE3D6,
	},
	{
		Key:   "sunset",
		Name:  "Sunset",
		Blurb: "coral, amber and plum",
		Rings: [3]uint32{0xFF7A5C, 0xFFB43D, 0xC04B8C},
		Spark: [3]uint32{0xFFA98F, 0xFFD08A, 0xE080B4},
		Glow:  0xFFB07A,
	},
	{
		Key:   "crimson",
		Name:  "Crimson",
		Blurb: "blood red and ember orange, hard and hot",
		Rings: [3]uint32{0xFF1744, 0xFF6A3D, 0xFFC247},
		Spark: [3]uint32{0xFF6B85, 0xFF9F7A, 0xFFE08A},
		Glow:  0xFF4A5E,
	},
	{
		Key:   "toxic",
		Name:  "Toxic",
		Blurb: "acid green and lime, radioactive",
		Rings: [3]uint32{0x39FF14, 0xB6FF3B, 0x00E5A0},
		Spark: [3]uint32{0x8CFF73, 0xD9FF8A, 0x7DF5CF},
		Glow:  0x5BFF3A,
	},
	{
		Key:   "aura",
		Name:  "Aura",
		Blurb: "deep violet and electric blue glow",
		Rings: [3]uint32{0xA855F7, 0x6366F1, 0x22D3EE},
		Spark: [3]uint32{0xC99BFA, 0x9EA2F6, 0x86E7F4},
		Glow:  0x8B5CF6,
	},
	{
		Key:   "gold",
		Name:  "Gold",
		Blurb: "molten gold and white heat",
		Rings: [3]uint32{0xFFB400, 0xFFD966, 0xFFF4C2},
		Spark: [3]uint32{0xFFD24D, 0xFFE699, 0xFFF9DD},
		Glow:  0xFFC933,
	},
}

// Draw paints every live ripple and spark onto the canvas. cx, cy and size
// are ignored: the effects live wherever the click happened.
func Draw(c *Canvas, s Skin, p Pose, cx, cy, size float64) {
	scale := 1.0
	if size > 0 {
		scale = size / 100
	}
	for _, r := range p.Ripples {
		k := r.Age / r.Life
		if k < 0 || k > 1 {
			continue
		}
		ease := 1 - math.Pow(1-k, 3)
		rad := r.Max * ease * scale
		fade := math.Pow(1-k, 1.4)
		col := RGB(s.Rings[r.Kind%3]).WithA(0.95 * fade)
		w := 2.2 + 9*(1-k)*scale
		c.Ring(r.X, r.Y, rad, rad, w, col)
		if k < 0.5 {
			// A soft puff of colour and a bright core at the very start.
			glow := RGB(s.Glow).WithA(0.30 * (1 - k/0.5))
			c.Circle(r.X, r.Y, rad*0.75, glow)
			c.Circle(r.X, r.Y, 9*scale*(1-k*1.6), RGB(s.Spark[r.Kind%3]).WithA(0.95*(1-k/0.5)))
		}
	}
	for _, sp := range p.Sparks {
		k := sp.Age / sp.Life
		if k < 0 || k > 1 {
			continue
		}
		fade := math.Pow(1-k, 1.6)
		col := RGB(s.Spark[sp.Hue%3]).WithA(fade)
		c.Circle(sp.X, sp.Y, sp.Size*1.5*scale*(1-0.3*k), col)
	}
}
