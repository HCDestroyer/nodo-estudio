package estudio

import (
	"math"
	"slices"

	"nodo/estudio/motor"
)

// lay puts an item in its place, in a picture of this size.
func (s *Studio) lay(it motor.Item, p Place) {
	v := s.size()
	w, h := float64(v.Width), float64(v.Height)
	px := func(part, of float64) int32 { return int32(math.Round(part / 100 * of)) }
	r := motor.Rect{X: float32(p.X / 100 * w), Y: float32(p.Y / 100 * h), W: float32(p.W() / 100 * w), H: float32(p.H() / 100 * h)}
	it.Stretch(r, [4]int32{px(p.Crop[0], w), px(p.Crop[1], h), px(p.Crop[2], w), px(p.Crop[3], h)})
	if !s.set.Output.Light {
		it.SetScale(wayTo(v.Width, v.Height, float32(p.Size/100*w), float32(p.Size/100*h)))
	}
	it.SetVisible(!p.Hidden)
}

// bare is the picture of a take as it comes, before it is put in its place.
func (o *one) bare() motor.Source {
	if o.inner != 0 {
		return o.inner.Source()
	}
	return o.scene.Source()
}

// arrange puts the parts of a mix in a scene, also while it is on air: what was there leaves once the new is in, so there is
// always a picture. Without changes in the parts, they only move. On the engine's thread.
func (s *Studio) arrange(scene motor.Scene, m *mixed, ids []string, places []Place, src func(string) motor.Source) {
	keys, heard := slices.Clone(ids), map[string]bool{}
	for i, id := range ids {
		if heard[id] { // the same input twice is heard once
			keys[i] = "quiet " + id
		}
		heard[id] = heard[id] || !places[i].Hidden // the engine does not play what is hidden
	}
	if !slices.Equal(m.keys, keys) || len(m.items) != len(ids) {
		old := *m
		*m = mixed{keys: keys}
		for i, id := range ids {
			var it motor.Item
			if p := src(id); p != 0 {
				if keys[i] != id {
					w := motor.NewScene(keys[i])
					v := s.size()
					w.Add(p, motor.Rect{W: float32(v.Width), H: float32(v.Height)}, false)
					w.Source().SetMuted(true)
					m.quiet = append(m.quiet, w)
					p = w.Source()
				}
				it = scene.Add(p, motor.Rect{W: 1, H: 1}, false)
				it.SetVisible(false) // until it is in its place
			}
			m.items = append(m.items, it)
		}
		defer old.clear()
	}
	for i, it := range m.items {
		if it != 0 {
			s.lay(it, places[i])
		}
	}
}

// mixed is what was put in a scene, in its order.
type mixed struct {
	keys  []string
	items []motor.Item
	quiet []motor.Scene // around those that are there again, without sound
}

func (m *mixed) clear() {
	for _, it := range m.items {
		if it != 0 {
			it.Remove()
		}
	}
	for _, w := range m.quiet {
		w.Release()
	}
	*m = mixed{}
}

func (s *Studio) part(id string) motor.Source {
	if p := s.open[id]; p != nil && (p.src != 0 || p.inner != 0) {
		return p.scene.Source()
	}
	return 0
}

// framing puts the picture of a take that is not a mix in its place. With none, it is seen whole. On the engine's thread.
func (s *Studio) framing(o *one, t Take) {
	if len(t.Places) == 0 {
		if o.inner == 0 {
			return
		}
		v := s.size()
		it := o.scene.Add(o.src, motor.Rect{W: float32(v.Width), H: float32(v.Height)}, false)
		o.framed.Remove()
		o.inner.Release()
		o.inner, o.framed, o.item, o.how = 0, 0, it, 0
		return
	}
	if o.inner == 0 {
		v := s.size()
		old := o.item
		o.inner = motor.NewScene(t.ID + " inside")
		o.item, o.how = o.inner.Add(o.src, motor.Rect{W: float32(v.Width), H: float32(v.Height)}, false), 0
		o.framed = o.scene.Add(o.inner.Source(), motor.Rect{W: 1, H: 1}, false)
		defer old.Remove()
	}
	s.lay(o.framed, t.Places[0])
}

// SetPlaces moves and cuts the inputs of a take, or changes which ones a mix has. It is seen at once, also on air.
func (s *Studio) SetPlaces(id string, parts []string, places []Place) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.set.take(id)
	if t == nil {
		return ErrNotFound
	}
	next := *t
	next.Places = places
	if t.Kind == KindMix {
		if len(places) == 0 {
			return ErrInvalid
		}
		next.Parts = slices.Clone(parts)
	}
	if err := s.set.checkInputs(&next); err != nil {
		return err
	}
	*t = next
	s.e.Do(func() { s.put(next) })
	s.show()
	s.keep()
	return nil
}

// put takes the inputs of a take to where its settings say. On the engine's thread.
func (s *Studio) put(t Take) {
	o := s.open[t.ID]
	switch {
	case o == nil:
	case t.Kind == KindMix:
		s.arrange(o.scene, &o.parts, t.Parts, t.Places, s.part)
		s.route()
	case t.Kind != KindWait:
		s.framing(o, t)
	}
}

// forgetTry closes the picture of TryPlaces. On the engine's thread.
func (s *Studio) forgetTry() {
	k := &s.draft
	k.tried.clear()
	k.try.Release()
	k.try = 0
}

// TryPlaces gives the picture of a take with its inputs in other places, for the window to show it. Nobody else sees it.
// Without id, no more. NewMix is one that has not been made yet.
func (s *Studio) TryPlaces(id string, parts []string, places []Place) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" {
		if s.draft.try != 0 {
			s.lookAt(0, motor.White)
		}
		return nil
	}
	t := s.set.take(id)
	if id == NewMix {
		t = &Take{Kind: KindMix}
	}
	if t == nil {
		return ErrNotFound
	}
	next := *t
	next.Places = places
	if t.Kind == KindMix {
		next.Parts = parts
		if len(places) == 0 && len(parts) > 0 {
			return ErrInvalid
		}
	} else if len(places) == 0 {
		next.Places = []Place{{Size: 100}}
	}
	if len(next.Places) > 0 { // a mix that has been emptied is seen in black
		if err := s.set.checkInputs(&next); err != nil {
			return err
		}
	}
	if s.draft.try == 0 || s.draft.page != id {
		s.lookAt(0, motor.White)
		s.e.Do(func() { s.draft.try = motor.NewScene("places") })
		s.lookAt(s.draft.try.Source(), motor.Black)
		s.draft.page = id
	}
	s.e.Do(func() {
		if next.Kind == KindMix {
			s.arrange(s.draft.try, &s.draft.tried, next.Parts, next.Places, s.part)
			return
		}
		s.arrange(s.draft.try, &s.draft.tried, []string{id}, next.Places, func(string) motor.Source {
			if o := s.open[id]; o != nil {
				return o.bare()
			}
			return 0
		})
	})
	return nil
}
