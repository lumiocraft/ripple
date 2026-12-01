package fx

import "math"

// Skin is one colour style for the effects.
type Skin struct {
	Key   string
	Name  string
	Blurb string
	Rings [3]uint32
	Spark [3]uint32
	Dot   uint32
}

// Skins are the colour styles, all original palettes.
var Skins = []Skin{
	{
		Key:   "pastel",
		Name:  "Pastel",
		Blurb: "soft peach, butter and sage",
		Rings: [3]uint32{0xFFA58C, 0xFFD58A, 0xB7D9A0},
		Spark: [3]uint32{0xFFC9B8, 0xFFE5B5, 0xD3EBC2},
		Dot:   0xFFE0D0,
	},
	{
		Key:   "neon",
		Name:  "Neon",
		Blurb: "orange, yellow and lime on dark",
		Rings: [3]uint32{0xFF6A1A, 0xFFE600, 0xA6FF3D},
		Spark: [3]uint32{0xFFA066, 0xFFF080, 0xD2FF8F},
		Dot:   0xFF8A3D,
	},
	{
		Key:   "ink",
		Name:  "Ink",
		Blurb: "quiet charcoal and stone",
		Rings: [3]uint32{0x6B645B, 0x9A9185, 0xC9C0B2},
		Spark: [3]uint32{0x9A9185, 0xBDB5A8, 0xDDD5C8},
		Dot:   0x9A9185,
	},
	{
		Key:   "moss",
		Name:  "Moss",
		Blurb: "moss, olive and sage",
		Rings: [3]uint32{0x5FAF73, 0x8FB45A, 0xC3D68F},
		Spark: [3]uint32{0x9BD1A9, 0xB9D18A, 0xDDE8B8},
		Dot:   0x8FB45A,
	},
	{
		Key:   "sunset",
		Name:  "Sunset",
		Blurb: "coral, amber and rose",
		Rings: [3]uint32{0xFF7A5C, 0xFFB43D, 0xC4506E},
		Spark: [3]uint32{0xFFA98F, 0xFFD08A, 0xE08AA0},
		Dot:   0xFFB07A,
	},
	{
		Key:   "crimson",
		Name:  "Crimson",
		Blurb: "blood red and ember orange, hard and hot",
		Rings: [3]uint32{0xFF1744, 0xFF6A3D, 0xFFC247},
		Spark: [3]uint32{0xFF6B85, 0xFF9F7A, 0xFFE08A},
		Dot:   0xFF4A5E,
	},
	{
		Key:   "toxic",
		Name:  "Toxic",
		Blurb: "acid green and lime, radioactive",
		Rings: [3]uint32{0x39FF14, 0xB6FF3B, 0xE6F23A},
		Spark: [3]uint32{0x8CFF73, 0xD9FF8A, 0xF0F78A},
		Dot:   0x5BFF3A,
	},
	{
		Key:   "clay",
		Name:  "Clay",
		Blurb: "terracotta, sand and brick",
		Rings: [3]uint32{0xD9622B, 0xE8A06B, 0xB5472A},
		Spark: [3]uint32{0xEE9A6C, 0xF2C9A0, 0xD98A6E},
		Dot:   0xE8895A,
	},
	{
		Key:   "gold",
		Name:  "Gold",
		Blurb: "molten gold and white heat",
		Rings: [3]uint32{0xFFB400, 0xFFD966, 0xFFF4C2},
		Spark: [3]uint32{0xFFD24D, 0xFFE699, 0xFFF9DD},
		Dot:   0xFFC933,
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
			// A bright core at the very start.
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

// legacyKeys maps style keys from earlier versions to their replacements, so a
// saved setting keeps working.
var legacyKeys = map[string]string{"ocean": "moss", "aura": "clay"}

// SkinIndex finds a style by key, following legacy names. Unknown keys give 0.
func SkinIndex(key string) int {
	if n, ok := legacyKeys[key]; ok {
		key = n
	}
	for i, sk := range Skins {
		if sk.Key == key {
			return i
		}
	}
	return 0
}
