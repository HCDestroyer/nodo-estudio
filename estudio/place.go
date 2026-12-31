package estudio

import (
	"math"
	"slices"
)

// Place is where an input goes in the picture, and how much of it is seen. All in parts of a hundred.
type Place struct {
	X      float64    `json:"x"` // the corner of what is seen of it
	Y      float64    `json:"y"`
	Size   float64    `json:"size"` // of the whole input: with 100 it is as big as the picture
	Crop   [4]float64 `json:"crop"` // what is cut of the input: left, top, right and bottom
	Hidden bool       `json:"hidden,omitempty"`
	Locked bool       `json:"locked,omitempty"`
	Look   *Look      `json:"look,omitempty"`
	Key    *Key       `json:"key,omitempty"`
	// Fit is how the input is in what the rest says. Then the cut is only of its place, and not of its picture.
	Fit   string     `json:"fit,omitempty"`
	Focus [2]float64 `json:"focus"` // of one that covers it, which part is seen: from -100, its left or its top, to 100

	join join // with its neighbours, worked out each time
}

// NewMix stands for a mix that is being put together and is not a scene yet.
const NewMix = "new"

// LayoutFree is a mix whose inputs were put by hand.
const LayoutFree = "free"

const (
	maxParts = 12
	leastCut = 2 // so much of an input is always left, in parts of a hundred
)

// W is how wide what is seen of it is.
func (p Place) W() float64 { return p.Size * (100 - p.Crop[0] - p.Crop[2]) / 100 }

// H is how high.
func (p Place) H() float64 { return p.Size * (100 - p.Crop[1] - p.Crop[3]) / 100 }

// check leaves a bit of it inside the picture, and a bit of it to be seen.
func (p *Place) check() error {
	for _, v := range append([]float64{p.X, p.Y, p.Size, p.Focus[0], p.Focus[1]}, p.Crop[:]...) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return ErrInvalid
		}
	}
	p.Size = min(max(p.Size, 2), 1000)
	for i := range 2 {
		a := min(max(p.Crop[i], 0), 100-leastCut)
		p.Crop[i], p.Crop[i+2] = a, min(max(p.Crop[i+2], 0), 100-leastCut-a)
	}
	p.X, p.Y = min(max(p.X, 1-p.W()), 99), min(max(p.Y, 1-p.H()), 99)
	p.Look, p.Key = p.Look.tidy(), p.Key.tidy()
	if !slices.Contains(fits, p.Fit) {
		p.Fit = FitHand
	}
	for i, v := range p.Focus {
		if p.Focus[i] = min(max(v, -100), 100); p.Fit != FitCover {
			p.Focus[i] = 0
		}
	}
	return nil
}

// boxes of the layouts that come ready: left, top, width and height.
var boxes = map[string][][4]float64{
	"side":   {{0, 0, 50, 100}, {50, 0, 50, 100}},
	"corner": {{0, 0, 100, 100}, {70, 67.78, 27, 27}},
	"three":  {{0, 0, 65.625, 100}, {65.625, 0, 34.375, 50}, {65.625, 50, 34.375, 50}},
	"four":   {{0, 0, 50, 50}, {50, 0, 50, 50}, {0, 50, 50, 50}, {50, 50, 50, 50}},
}

// fill is an input that covers a box: what does not fit is cut by the same amount at both sides.
func fill(b [4]float64) Place {
	size := max(b[2], b[3])
	x, y := (1-b[2]/size)*50, (1-b[3]/size)*50
	return Place{X: b[0], Y: b[1], Size: size, Crop: [4]float64{x, y, x, y}, Fit: FitCover}
}

// placesOf gives the places of a layout that comes ready.
func placesOf(layout string) []Place {
	var out []Place
	for _, b := range boxes[layout] {
		out = append(out, fill(b))
	}
	return out
}

// checkPlaces looks at where the inputs of a take go. A mix has a place for each one; the others, one or none.
func (t *Take) checkPlaces() error {
	t.Places = slices.Clone(t.Places)
	if t.Kind != KindMix {
		t.Blend = 0
	}
	if !aColor.MatchString(t.Back) || t.Kind != KindMix && len(t.Places) == 0 {
		t.Back = ""
	}
	switch {
	case t.Kind != KindMix && (len(t.Places) > 1 || t.Kind == KindWait && len(t.Places) > 0):
		return ErrInvalid
	case t.Kind == KindMix && len(t.Places) == 0:
		if len(t.Parts) == 0 || len(t.Parts) != Layouts[t.Layout] {
			return ErrInvalid
		}
		t.Places = placesOf(t.Layout)
	case t.Kind == KindMix:
		if len(t.Places) != len(t.Parts) || len(t.Parts) > maxParts {
			return ErrInvalid
		}
	}
	for i := range t.Places {
		if err := t.Places[i].check(); err != nil {
			return err
		}
	}
	if t.Kind == KindMix {
		t.Layout = layoutOf(t.Places)
		if t.Blend = min(max(t.Blend, 0), mostBlend); math.IsNaN(t.Blend) {
			t.Blend = 0
		}
	} else if len(t.Places) == 1 && t.Back == "" {
		if p := t.Places[0]; p.onlyFits() && !p.Locked && (p.Fit == FitHand || p.Fit == FitWhole) {
			t.Places = nil // as it comes
		}
	}
	return nil
}

// layoutOf says which of the layouts that come ready this is, if any.
func layoutOf(places []Place) string {
	near := func(a, b Place) bool {
		same := a.Hidden == b.Hidden && math.Abs(a.X-b.X)+math.Abs(a.Y-b.Y)+math.Abs(a.Size-b.Size) < .05
		for i := range a.Crop {
			same = same && math.Abs(a.Crop[i]-b.Crop[i]) < .05
		}
		return same
	}
	for name := range boxes {
		if slices.EqualFunc(places, placesOf(name), near) {
			return name
		}
	}
	return LayoutFree
}
