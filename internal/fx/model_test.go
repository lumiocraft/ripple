package fx

import (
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
