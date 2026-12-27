package estudio

import (
	"slices"
	"time"
)

// Cues are the graphics that come by themselves with a scene, or with a camera of the mixer.
type Cues struct {
	Live []string `json:"live,omitempty"` // while it is on air
	Next []string `json:"next,omitempty"` // while it is the one that comes next
}

const maxCues = 12

func (c *Cues) tidy() {
	for _, l := range []*[]string{&c.Live, &c.Next} {
		out := []string{}
		for _, id := range *l {
			if id != "" && len(id) < 40 && len(out) < maxCues && !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
		*l = out
		if len(out) == 0 {
			*l = nil
		}
	}
}

// cued are the graphics that go with what is on air and with what comes next. on is the camera on air in the mixer, and next
// the one after it, if there is one.
func (s *Settings) cued(on chosen, next int, known bool) map[string]bool {
	out := map[string]bool{}
	add := func(ids []string) {
		for _, id := range ids {
			out[id] = true
		}
	}
	// The scenes that are seen in one: itself, and what it is made of.
	in := func(id string) (all []*Take) {
		t := s.take(id)
		if t == nil {
			return nil
		}
		all = append(all, t)
		for i, p := range t.Parts {
			if q := s.take(p); q != nil && (i >= len(t.Places) || !t.Places[i].Hidden) {
				all = append(all, q)
			}
		}
		return all
	}
	air := in(s.Program)
	for _, t := range air {
		add(t.Live)
		if t.Mixer != nil {
			add(t.Mixer.Names[on.input].Live)
			if known {
				add(t.Mixer.Names[next].Next)
			}
		}
	}
	if s.Preview == s.Program {
		return out
	}
	for _, t := range in(s.Preview) {
		add(t.Next)
		if t.Mixer != nil && !slices.Contains(air, t) { // that camera is the one that will be seen
			add(t.Mixer.Names[on.input].Next)
		}
	}
	return out
}

// follow is which graphics came by themselves.
type follow struct {
	want map[string]bool // nil until the first time
	ours map[string]bool
}

// step says which graphics to turn on and off now. Only what changes counts: a graphic that somebody turns off stays off until
// its camera comes again, and one that somebody had turned on stays when the camera leaves.
func (f *follow) step(want map[string]bool, lit func(string) bool) (on, off []string) {
	if f.want == nil { // it opened with what it had
		f.want, f.ours = map[string]bool{}, map[string]bool{}
		for id := range want {
			if lit(id) {
				f.want[id], f.ours[id] = true, true
			}
		}
	}
	for id := range f.want {
		if !want[id] {
			if f.ours[id] && lit(id) {
				off = append(off, id)
			}
			delete(f.ours, id)
		}
	}
	for id := range want {
		if !f.want[id] && !lit(id) {
			on = append(on, id)
			f.ours[id] = true
		}
	}
	f.want = want
	slices.Sort(on)
	slices.Sort(off)
	return on, off
}

// tendCues brings and takes away the graphics of the cameras. s.mu is held.
func (s *Studio) tendCues() {
	next, known := s.desk.next()
	on, off := s.cues.step(s.set.cued(s.desk.chosen(), next, known), func(id string) bool {
		g := s.set.graphic(id)
		return g != nil && g.On
	})
	some := false
	for i, id := range append(off, on...) {
		if g := s.set.graphic(id); g != nil {
			s.set.show(g, i >= len(off))
			s.shown[id] = time.Now()
			some = true
		}
	}
	if some {
		s.graphicsChanged()
	}
}
