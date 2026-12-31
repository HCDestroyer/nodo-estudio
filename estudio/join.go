package estudio

import "math"

// mostBlend is how wide the place where two inputs are together can be, in parts of a hundred of how wide the picture is.
const mostBlend = 60

// join is how much an input goes over its neighbours and how it comes: at its left, top, right and bottom. In parts of a hundred of
// the picture.
type join struct{ grow, fade [4]float64 }

func (j join) none() bool { return j == join{} }

// melt makes the inputs whose sides touch go one into the other, instead of ending in a cut: both reach further, and the one that is
// above comes little by little. shape is how many times wider than high the picture is.
func melt(places []Place, blend, shape float64) []Place {
	out := append([]Place(nil), places...)
	if blend <= 0 {
		return out
	}
	const near = .5
	plain := func(p Place) bool { return p.Look == nil && !p.Hidden }
	for i := range out {
		for k := range i {
			up, low := &out[i], &out[k]
			if !plain(*up) || !plain(*low) {
				continue
			}
			a, b := [4]float64{up.X, up.Y, up.X + up.W(), up.Y + up.H()}, [4]float64{low.X, low.Y, low.X + low.W(), low.Y + low.H()}
			for side := range 4 {
				far, across := (side+2)%4, 1-side%2
				if math.Abs(a[side]-b[far]) > near || min(a[across+2], b[across+2])-max(a[across], b[across]) < 1 {
					continue
				}
				wide := blend
				if side%2 == 1 { // as wide as the others, to who looks
					wide *= shape
				}
				axis := side % 2
				wide = min(wide, a[axis+2]-a[axis], b[axis+2]-b[axis])
				up.join.grow[side] = max(up.join.grow[side], wide/2)
				low.join.grow[far] = max(low.join.grow[far], wide/2)
				up.join.fade[side] = max(up.join.fade[side], wide)
			}
		}
	}
	return out
}

// further makes a picture that was put in a box reach a bigger one. What was seen stays where it was while there is more of the
// picture to show; otherwise it is made bigger.
func (s seat) further(b, to box, w, h int, stretch bool) seat {
	if s.none || b == to {
		return s
	}
	if stretch {
		return seat{at: to, drawn: [2]float64{to[2], to[3]}}
	}
	size := [2]float64{float64(w), float64(h)}
	k := s.drawn[0] / size[0]
	var fills [2]bool
	for i := range 2 {
		fills[i] = s.at[i+2] > b[i+2]-1.5
		if fills[i] {
			k = max(k, to[i+2]/size[i])
		}
	}
	was := s.drawn[0] / size[0]
	out := seat{drawn: [2]float64{size[0] * k, size[1] * k}}
	for i := range 2 {
		center := float64(s.cut[i]) + s.at[i+2]/2/was // of what was seen, in its own pixels
		middle := s.at[i] + s.at[i+2]/2
		first := middle - center*k // where all of it would begin
		if fills[i] {
			first = min(max(first, to[i]+to[i+2]-size[i]*k), to[i])
		}
		low, high := max(first, to[i]), min(first+size[i]*k, to[i]+to[i+2])
		if high-low < .01 {
			return s
		}
		n := int32(size[i])
		a := min(max(int32(math.Round((low-first)/k)), 0), n-1)
		out.cut[i], out.cut[i+2] = a, min(max(int32(math.Round((first+size[i]*k-high)/k)), 0), n-1-a)
		out.at[i], out.at[i+2] = low, high-low
	}
	return out
}
