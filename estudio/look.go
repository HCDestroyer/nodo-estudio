package estudio

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Look is how an input is seen in its place: the shape it is cut to, and the line and the light around it.
type Look struct {
	Shape  string   `json:"shape,omitempty"`  // without one, a box
	Round  float64  `json:"round,omitempty"`  // of its corners: 100 is as much as fits
	Soft   float64  `json:"soft,omitempty"`   // its edge goes little by little into what is behind: with 100, from the middle
	Edge   float64  `json:"edge,omitempty"`   // how wide the line is, in parts of a hundred of the height of the picture
	Colors []string `json:"colors,omitempty"` // of the line and its light: one, or several one after another around it
	Glow   float64  `json:"glow,omitempty"`   // the light of a neon: 0 to 100
	Motion string   `json:"motion,omitempty"` // of the light
	Sides  string   `json:"sides,omitempty"`  // where the line is; without it, all around
}

const (
	mostEdge   = 6
	mostColors = 6 // as in the engine
	maxStyles  = 60
)

// Style is a look that is kept with a name, to be used again.
type Style struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Look Look   `json:"look"`
}

func (s *Style) check() error {
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" || len(s.Name) > 200 {
		return ErrInvalid
	}
	l := s.Look.tidy()
	if l == nil {
		return ErrInvalid
	}
	s.Look = *l
	return nil
}

// repairStyles leaves the ones that can be used.
func (s *Settings) repairStyles() {
	s.Styles = slices.DeleteFunc(s.Styles, func(x Style) bool { return x.ID == "" })
	out := []Style{}
	for _, x := range s.Styles {
		if x.check() == nil && len(out) < maxStyles {
			out = append(out, x)
		}
	}
	s.Styles = out
}

// SaveStyle keeps a look, new or in the place of the one that has its ID. The inputs that were made with it do not change.
func (s *Studio) SaveStyle(x Style) (Style, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := x.check(); err != nil {
		return x, err
	}
	at := slices.IndexFunc(s.set.Styles, func(o Style) bool { return o.ID == x.ID })
	switch {
	case x.ID != "" && at < 0:
		return x, ErrNotFound
	case at >= 0:
		s.set.Styles = slices.Clone(s.set.Styles)
		s.set.Styles[at] = x
	case len(s.set.Styles) >= maxStyles:
		return x, ErrFull
	default:
		x.ID = random(8)
		s.set.Styles = append(slices.Clone(s.set.Styles), x)
	}
	s.keep()
	return x, nil
}

// DropStyle forgets a look.
func (s *Studio) DropStyle(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.set.Styles = slices.DeleteFunc(slices.Clone(s.set.Styles), func(x Style) bool { return x.ID == id })
	s.keep()
}

// figures are the shapes, by their corners in a box of 100 by 100, one after another as the hands of a clock go.
var figures = map[string][][2]float64{
	"":         {{0, 0}, {100, 0}, {100, 100}, {0, 100}},
	"circle":   {{0, 0}, {100, 0}, {100, 100}, {0, 100}}, // as round as it can be, and as wide as high
	"triangle": {{50, 0}, {100, 100}, {0, 100}},
	"down":     {{0, 0}, {100, 0}, {50, 100}},
	"diamond":  {{50, 0}, {100, 50}, {50, 100}, {0, 50}},
	"hexagon":  {{25, 0}, {75, 0}, {100, 50}, {75, 100}, {25, 100}, {0, 50}},
	"slant":    {{18, 0}, {100, 0}, {82, 100}, {0, 100}},
	"star":     star(),
}

var (
	lights = []string{"", "pulse", "run", "spin"} // in the order of the engine
	edges  = []string{"", "sides", "ends"}        // all around, at the left and the right, or above and below
)

func star() (out [][2]float64) {
	for i := range 10 {
		r := 50.0
		if i%2 == 1 {
			r = 22
		}
		sin, cos := math.Sincos(float64(i) * math.Pi / 5)
		out = append(out, [2]float64{50 + r*sin, 50 - r*cos})
	}
	return out
}

// tidy leaves in it what can be drawn. One that changes nothing is none.
func (l *Look) tidy() *Look {
	if l == nil {
		return nil
	}
	v := *l
	if figures[v.Shape] == nil {
		v.Shape = ""
	}
	for _, x := range []struct {
		v    *float64
		most float64
	}{{&v.Round, 100}, {&v.Soft, 100}, {&v.Edge, mostEdge}, {&v.Glow, 100}} {
		if !(*x.v > 0) { // what is not a number neither
			*x.v = 0
		}
		*x.v = min(*x.v, x.most)
	}
	v.Colors = slices.DeleteFunc(slices.Clone(v.Colors), func(c string) bool { return !aColor.MatchString(c) })
	if v.Colors = v.Colors[:min(len(v.Colors), mostColors)]; len(v.Colors) == 0 {
		v.Colors = nil
	}
	if !slices.Contains(lights, v.Motion) {
		v.Motion = ""
	}
	if !slices.Contains(edges, v.Sides) {
		v.Sides = ""
	}
	if v.Shape == "" && v.Round == 0 && v.Soft == 0 && v.Edge == 0 && v.Glow == 0 {
		return nil
	}
	return &v
}

// outline gives the corners of the shape in a box, moved inside by the round that is given to them.
func (l *Look) outline(x, y, w, h float64) (pts [][2]float64, round float64) {
	if l.Shape == "circle" {
		side := min(w, h)
		x, y, w, h = x+(w-side)/2, y+(h-side)/2, side, side
	}
	for _, p := range figures[l.Shape] {
		pts = append(pts, [2]float64{x + p[0]/100*w, y + p[1]/100*h})
	}
	n := len(pts)
	turn := make([]float64, n) // how much a side loses in each corner for each unit that it is moved inside
	for i, p := range pts {
		a, b := pts[(i+n-1)%n], pts[(i+1)%n]
		ux, uy := unit(p[0]-a[0], p[1]-a[1])
		vx, vy := unit(b[0]-p[0], b[1]-p[1])
		turn[i] = (ux*vy - uy*vx) / max(1+ux*vx+uy*vy, .01)
	}
	fits, area, around := min(w, h)/2, 0.0, 0.0
	for i, p := range pts { // no side is lost
		q := pts[(i+1)%n]
		area += p[0]*q[1] - q[0]*p[1]
		around += math.Hypot(q[0]-p[0], q[1]-p[1])
		if both := turn[i] + turn[(i+1)%n]; both > 0 {
			fits = min(fits, math.Hypot(q[0]-p[0], q[1]-p[1])/both)
		}
	}
	switch l.Shape {
	case "circle":
		round = w / 2
	case "":
		round = l.Round / 100 * fits
	default: // it is still seen what it was
		round = l.Round / 100 * .8 * min(fits, area/max(around, 1e-6))
	}
	if round <= 0 {
		return pts, 0
	}
	out := make([][2]float64, len(pts))
	for i, p := range pts { // where the two sides that meet here do, once both are moved inside
		a, b := pts[(i+n-1)%n], pts[(i+1)%n]
		ux, uy := unit(p[0]-a[0], p[1]-a[1])
		vx, vy := unit(b[0]-p[0], b[1]-p[1])
		k := round / max(1+ux*vx+uy*vy, .05)
		out[i] = [2]float64{p[0] - k*(uy+vy), p[1] + k*(ux+vx)}
	}
	return out, round
}

func unit(x, y float64) (float64, float64) {
	n := max(math.Hypot(x, y), 1e-9)
	return x / n, y / n
}

func rgb(s string) (out [3]float32) {
	v, err := strconv.ParseUint(s[min(1, len(s)):], 16, 32)
	if err != nil || len(s) != 7 {
		v = 0xb8ff3d
	}
	return [3]float32{float32(v>>16&255) / 255, float32(v>>8&255) / 255, float32(v&255) / 255}
}
