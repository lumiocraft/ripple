package fx

import (
	"math"
	"math/rand"
)

// Rect is a screen rectangle in pixels.
type Rect struct{ X, Y, W, H float64 }

// Input is one tick of the outside world.
type Input struct {
	Perch    Point
	HasPerch bool
	Cursor   Point
	Click    bool
	Dragging bool
	CanvasW  int
	CanvasH  int
}

// Ripple is one expanding ring left by a click.
type Ripple struct {
	X, Y float64
	Age  float64
	Life float64
	Max  float64
	Kind int
}

// Spark is one little dot thrown out by a click.
type Spark struct {
	X, Y float64
	VX   float64
	VY   float64
	Age  float64
	Life float64
	Size float64
	Hue  int
}

// Pose is one frame ready to draw.
type Pose struct {
	T       float64
	Ripples []Ripple
	Sparks  []Spark
}

// Model holds every live effect. No Windows code lives here.
type Model struct {
	Skin    int
	Pos     Point
	t       float64
	ripples []Ripple
	sparks  []Spark
	rnd     *rand.Rand
}

// NewModel starts with nothing on screen.
func NewModel(seed int64) *Model {
	return &Model{rnd: rand.New(rand.NewSource(seed))}
}

// Spawn puts a ripple and a handful of sparks at a screen point.
func (m *Model) Spawn(x, y float64) {
	m.ripples = append(m.ripples, Ripple{
		X:    x,
		Y:    y,
		Life: 0.75 + m.rnd.Float64()*0.25,
		Max:  70 + m.rnd.Float64()*40,
		Kind: m.rnd.Intn(2),
	})
	if len(m.ripples) > 24 {
		m.ripples = m.ripples[len(m.ripples)-24:]
	}
	n := 7 + m.rnd.Intn(6)
	for i := 0; i < n; i++ {
		a := m.rnd.Float64() * math.Pi * 2
		sp := 90 + m.rnd.Float64()*160
		m.sparks = append(m.sparks, Spark{
			X:    x,
			Y:    y,
			VX:   math.Cos(a) * sp,
			VY:   math.Sin(a) * sp * 0.8,
			Life: 0.45 + m.rnd.Float64()*0.35,
			Size: 1.6 + m.rnd.Float64()*2.4,
			Hue:  m.rnd.Intn(3),
		})
	}
	if len(m.sparks) > 400 {
		m.sparks = m.sparks[len(m.sparks)-400:]
	}
}

// Chirp keeps the tray icon click doing something pleasant.
func (m *Model) Chirp(w, h int) { m.Spawn(float64(w)/2, float64(h)/2) }

// Update advances every effect by dt seconds.
func (m *Model) Update(dt float64, in Input) {
	if dt <= 0 {
		return
	}
	if dt > 0.1 {
		dt = 0.1
	}
	m.t += dt
	if in.Click {
		m.Spawn(in.Cursor.X, in.Cursor.Y)
	}

	keepR := m.ripples[:0]
	for _, r := range m.ripples {
		r.Age += dt
		if r.Age < r.Life {
			keepR = append(keepR, r)
		}
	}
	m.ripples = keepR

	keepS := m.sparks[:0]
	for _, s := range m.sparks {
		s.Age += dt
		if s.Age >= s.Life {
			continue
		}
		s.VY += 260 * dt
		s.VX *= 1 - 1.8*dt
		s.X += s.VX * dt
		s.Y += s.VY * dt
		keepS = append(keepS, s)
	}
	m.sparks = keepS
}

// Idle is true when there is nothing left to draw.
func (m *Model) Idle() bool { return len(m.ripples) == 0 && len(m.sparks) == 0 }

// Pose builds the frame to draw. size scales the effects.
func (m *Model) Pose(cursor Point, size float64) Pose {
	return Pose{T: m.t, Ripples: m.ripples, Sparks: m.sparks}
}
