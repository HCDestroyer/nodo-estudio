package estudio

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"slices"

	_ "golang.org/x/image/webp"
)

// Ways for an input to be in its place. The first one is by hand: as big as its size says, with its own shape, and cut.
const (
	FitHand    = ""
	FitWhole   = "whole"   // all of it is seen; what is left of its place stays empty
	FitCover   = "cover"   // its place is filled; what does not fit is not seen
	FitStretch = "stretch" // its place is filled with all of it, and its shape changes
)

var fits = []string{FitHand, FitWhole, FitCover, FitStretch}

// shaped are the kinds of take whose picture may have any shape. The others are drawn as big as the program.
var shaped = []string{KindCamera, KindPhone, KindScreen, KindWindow, KindImage, KindVideo, KindStream}

// mostSide is the longest side of a picture that a video card takes: a longer one would be seen in black.
const mostSide = 16384

// checkSize looks at how big a picture is. What this does not know how to read is left to the engine.
func checkSize(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return ErrNotFound
	}
	defer f.Close()
	if c, _, err := image.DecodeConfig(f); err == nil && max(c.Width, c.Height) > mostSide {
		return ErrBig
	}
	return nil
}

// box is a part of the picture of the program, in pixels: left, top, width and height.
type box [4]float64

// seat is where a picture goes, and how much of it is cut: left, top, right and bottom, in its own pixels.
type seat struct {
	at  box
	cut [4]int32
	// drawn is how big all of it would be, with what is cut.
	drawn [2]float64
	none  bool // nothing of it is seen
}

// inside puts a shape whole in the middle of a box.
func inside(b box, w, h float64) box {
	k := min(b[2]/w, b[3]/h)
	return box{b[0] + (b[2]-w*k)/2, b[1] + (b[3]-h*k)/2, w * k, h * k}
}

// spot is its place in a program of wide by high, and to is as far as it reaches when it goes into its neighbours.
func (p Place) spot(wide, high int) (b, to box) {
	x, y := float64(wide)/100, float64(high)/100
	b, g := box{p.X * x, p.Y * y, p.W() * x, p.H() * y}, p.join.grow
	return b, box{b[0] - g[0]*x, b[1] - g[1]*y, b[2] + (g[0]+g[2])*x, b[3] + (g[1]+g[3])*y}
}

// sit says where a picture of w by h goes in a program of wide by high.
func (p Place) sit(w, h, wide, high int) seat {
	b, to := p.spot(wide, high)
	return p.within(b, w, h, wide, high).further(b, to, w, h, p.Fit == FitStretch)
}

func (p Place) within(b box, w, h, wide, high int) seat {
	x, y := float64(wide)/100, float64(high)/100
	pw, ph := float64(w), float64(h)
	if w <= 0 || h <= 0 {
		return seat{none: true}
	}
	switch p.Fit {
	case FitWhole:
		at := inside(b, pw, ph)
		return seat{at: at, drawn: [2]float64{at[2], at[3]}}
	case FitStretch:
		return seat{at: b, drawn: [2]float64{b[2], b[3]}}
	case FitCover:
		k := max(b[2]/pw, b[3]/ph)
		left, right := share(min(pw-b[2]/k, pw-1), p.Focus[0])
		top, bottom := share(min(ph-b[3]/k, ph-1), p.Focus[1])
		return seat{at: b, cut: [4]int32{left, top, right, bottom}, drawn: [2]float64{pw * k, ph * k}}
	}
	all := inside(box{(p.X - p.Crop[0]*p.Size/100) * x, (p.Y - p.Crop[1]*p.Size/100) * y, p.Size * x, p.Size * y}, pw, ph)
	k := all[2] / pw
	s := seat{at: all, drawn: [2]float64{all[2], all[3]}}
	for i, n := range []int32{int32(w), int32(h)} {
		low, high := max(all[i], b[i]), min(all[i]+all[i+2], b[i]+b[i+2])
		if high-low < .01 {
			return seat{none: true} // it was all cut
		}
		a := min(max(int32(math.Round((low-all[i])/k)), 0), n-1)
		z := min(max(int32(math.Round((all[i]+all[i+2]-high)/k)), 0), n-1-a)
		s.cut[i], s.cut[i+2] = a, z
		s.at[i], s.at[i+2] = low, high-low
	}
	return s
}

// share cuts what does not fit between two sides. With focus 0 it is the same at both; with -100 the first part is seen.
func share(over, focus float64) (first, last int32) {
	all := math.Round(max(over, 0))
	a := math.Round(all * (100 + focus) / 200)
	return int32(a), int32(all - a)
}

// onlyFits is an input as big as the picture, that is not cut nor has anything around it.
func (p Place) onlyFits() bool {
	return p.X == 0 && p.Y == 0 && p.Size == 100 && p.Crop == [4]float64{} && p.Look == nil && p.Key == nil && !p.Hidden
}

// fitOf is the way for a new take to be in the picture: the last one that was chosen for those that come.
func (s *Settings) fitOf(t *Take) {
	if len(t.Places) == 0 && s.Fit != FitHand && slices.Contains(shaped, t.Kind) {
		t.Places = []Place{{Size: 100, Fit: s.Fit}}
	}
}
