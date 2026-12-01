package fx

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestSpawnMakesRingAndSparks(t *testing.T) {
	m := NewModel(1)
	m.Spawn(400, 300)
	p := m.Pose(Point{}, 100)
	if len(p.Ripples) != 1 {
		t.Fatalf("want 1 ripple, got %d", len(p.Ripples))
	}
	if len(p.Sparks) < 5 {
		t.Fatalf("want sparks, got %d", len(p.Sparks))
	}
}

func TestEffectsExpire(t *testing.T) {
	m := NewModel(2)
	m.Spawn(10, 10)
	for i := 0; i < 200; i++ {
		m.Update(1.0/30, Input{Cursor: Point{X: 0, Y: 0}})
	}
	if !m.Idle() {
		t.Fatalf("effects did not expire: %d ripples %d sparks", len(m.ripples), len(m.sparks))
	}
}

func TestClickSpawns(t *testing.T) {
	m := NewModel(3)
	m.Update(1.0/30, Input{Click: true, Cursor: Point{X: 123, Y: 45}})
	p := m.Pose(Point{}, 100)
	if len(p.Ripples) != 1 || p.Ripples[0].X != 123 || p.Ripples[0].Y != 45 {
		t.Fatalf("click did not spawn at the cursor: %+v", p.Ripples)
	}
}

func TestDrawPaints(t *testing.T) {
	for _, s := range Skins {
		m := NewModel(5)
		m.Spawn(60, 60)
		for i := 0; i < 6; i++ {
			m.Update(1.0/30, Input{})
		}
		c := NewCanvas(120, 120, 2)
		Draw(c, s, m.Pose(Point{}, 100), 0, 0, 100)
		img := c.Downsample()
		opaque := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				opaque++
			}
		}
		if opaque < 100 {
			t.Fatalf("theme %s drew %d pixels", s.Key, opaque)
		}
	}
}

func hueOf(v uint32) (float64, float64) {
	r, g, b := float64(v>>16&255)/255, float64(v>>8&255)/255, float64(v&255)/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := mx - mn
	if d == 0 {
		return 0, 0
	}
	var h float64
	switch mx {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, d / mx
}

func TestNoColdHuesInAnyStyle(t *testing.T) {
	for _, s := range Skins {
		all := append(append([]uint32{s.Dot}, s.Rings[:]...), s.Spark[:]...)
		for _, v := range all {
			h, sat := hueOf(v)
			if sat > 0.1 && h >= 160 && h <= 305 {
				t.Errorf("style %s uses %06X (hue %.0f), inside the banned cold range", s.Key, v, h)
			}
		}
	}
}

func TestSkinIndexFollowsLegacyKeys(t *testing.T) {
	if Skins[SkinIndex("ocean")].Key != "moss" || Skins[SkinIndex("aura")].Key != "clay" {
		t.Fatal("old style keys must map to their replacements")
	}
	if SkinIndex("nope") != 0 || Skins[SkinIndex("gold")].Key != "gold" {
		t.Fatal("unknown key falls back to the first style, known keys are found")
	}
}

func TestDemoGIFPaletteHasNoColdColours(t *testing.T) {
	dir := t.TempDir()
	if err := WriteDemoGIF(dir+"/d.gif", 0); err != nil {
		t.Fatal(err)
	}
	// every palette colour is a blend of frame colours; check by rendering a frame
	m := NewModel(4)
	m.Spawn(100, 100)
	m.Update(0.2, Input{})
	img := Frame(m, 320, 240, nil, nil)
	pal := buildPalette([]*image.NRGBA{img})
	for _, c := range pal {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		h, sat := hueOf(uint32(n.R)<<16 | uint32(n.G)<<8 | uint32(n.B))
		if sat > 0.15 && h >= 195 && h <= 305 {
			t.Fatalf("cold colour in palette: %v hue %.0f", n, h)
		}
	}
}
