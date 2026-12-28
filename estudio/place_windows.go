package estudio

import (
	"slices"
	"strings"

	"nodo/estudio/motor"
)

// lay puts an item in its place, and in it again each time that its picture has another size: a telephone that was turned, a
// window that was made bigger. The shell is the one that is around it, if any.
func (s *Studio) lay(it motor.Item, src motor.Source, p Place, k *shell) {
	v, light := s.size(), s.set.Output.Light
	s.e.Seat(it, src, func(w, h int) motor.Seat {
		to := p.sit(w, h, v.Width, v.Height)
		if k != nil {
			b := to.at
			if p.Fit != FitWhole || to.none { // the line is around its place; around the picture, when it does not fill it
				b = box{p.X / 100 * float64(v.Width), p.Y / 100 * float64(v.Height), p.W() / 100 * float64(v.Width), p.H() / 100 * float64(v.Height)}
			}
			k.dress(p.Look, b, v)
		}
		if to.none {
			return motor.Seat{Out: true}
		}
		how := motor.ScaleFast
		if !light {
			how = wayTo(w, h, float32(to.drawn[0]), float32(to.drawn[1]))
		}
		return motor.Seat{At: motor.Rect{X: float32(to.at[0]), Y: float32(to.at[1]), W: float32(to.at[2]), H: float32(to.at[3])}, Cut: to.cut, Scale: how}
	})
	it.SetVisible(!p.Hidden)
	if k != nil {
		k.out.SetVisible(!p.Hidden)
	}
}

// shell is around an input that has a shape, or that is there again without its sound: a picture of its own, as big as all of it,
// where the shape is cut and its light has room.
type shell struct {
	scene motor.Scene
	out   motor.Item
	shape *motor.Shape // none when it is only quiet
}

func (k *shell) clear() {
	k.out.Remove()
	if k.shape != nil {
		k.shape.Release(k.scene.Source())
	}
	k.scene.Release()
}

// dress gives a shell a shape in a part of the picture.
func (k *shell) dress(l *Look, b box, v motor.Video) {
	if k.shape == nil || l == nil {
		return
	}
	w, h := float64(v.Width), float64(v.Height)
	x, y, wide, high := b[0], b[1], b[2], b[3]
	pts, round := l.outline(x, y, wide, high)
	d := motor.Look{Corners: len(pts), Round: float32(round), Edge: float32(l.Edge / 100 * h), Wide: float32(w), High: float32(h),
		Middle: [2]float32{float32(x + wide/2), float32(y + high/2)}, Half: [2]float32{float32(wide / 2), float32(high / 2)},
		Motion: slices.Index(lights, l.Motion), Sides: slices.Index(edges, l.Sides)}
	for _, c := range l.Colors {
		d.Colors[d.Count] = rgb(c)
		d.Count++
	}
	if d.Count == 0 {
		d.Colors[0], d.Count = rgb(""), 1
	}
	if l.Shape == "" {
		d.Band = max(d.Edge, d.Round, 1)
	}
	if l.Glow > 0 {
		d.Glow, d.Strength = float32((.01+l.Glow/100*.07)*h), float32(.4+l.Glow/100*.6)
	}
	if l.Shape == "circle" {
		d.Half = [2]float32{float32(min(wide, high) / 2), float32(min(wide, high) / 2)}
	}
	for i := range d.Points {
		q := pts[0] // it is closed
		if i < len(pts) {
			q = pts[i]
		}
		d.Points[i] = [2]float32{float32(q[0]), float32(q[1])}
	}
	k.shape.Set(d)
}

// arrange puts the parts of a mix in a scene, also while it is on air: what was there leaves once the new is in, so there is
// always a picture. Without changes in the parts, they only move. back is the colour behind them. On the engine's thread.
func (s *Studio) arrange(scene motor.Scene, m *mixed, ids []string, places []Place, back string, src func(string, Place) motor.Source) {
	keys, heard, from := slices.Clone(ids), map[string]bool{}, make([]motor.Source, len(ids))
	for i, id := range ids {
		from[i] = src(id, places[i])
		if heard[id] { // the same input twice is heard once
			keys[i] = "quiet " + id
		}
		if places[i].Look != nil {
			keys[i] = "shape " + keys[i]
		}
		heard[id] = heard[id] || !places[i].Hidden // the engine does not play what is hidden
	}
	if !slices.Equal(m.keys, keys) || !slices.Equal(m.from, from) {
		old := *m
		*m = mixed{keys: keys, from: from, back: old.back, under: old.under, color: old.color}
		old.back, old.under = 0, 0
		for i, id := range ids {
			var it motor.Item
			var k *shell
			if p := from[i]; p != 0 {
				if keys[i] != id {
					k = &shell{scene: motor.NewScene(keys[i])}
					k.scene.Source().SetMuted(strings.HasSuffix(keys[i], "quiet "+id))
					it = k.scene.Add(p, motor.Rect{W: 1, H: 1}, false)
					if places[i].Look != nil {
						k.shape = motor.NewShape(k.scene.Source())
					}
					v := s.size()
					k.out = scene.Add(k.scene.Source(), motor.Rect{W: float32(v.Width), H: float32(v.Height)}, false)
					k.out.SetVisible(false)
				} else {
					it = scene.Add(p, motor.Rect{W: 1, H: 1}, false)
				}
				it.SetVisible(false) // until it is in its place
			}
			m.items, m.shells = append(m.items, it), append(m.shells, k)
		}
		defer old.clear(s.e)
	}
	for i, it := range m.items {
		if it != 0 {
			s.lay(it, from[i], places[i], m.shells[i])
		}
	}
	if back != m.color {
		was, item := m.back, m.under
		m.back, m.under, m.color = 0, 0, back
		if back != "" {
			v, c := s.size(), rgb(back)
			full := 0xff000000 | uint32(c[2]*255+.5)<<16 | uint32(c[1]*255+.5)<<8 | uint32(c[0]*255+.5)
			m.back = motor.NewSource("color_source_v3", "back", motor.Settings{"color": full, "width": v.Width, "height": v.Height})
			m.under = scene.Add(m.back, motor.Rect{W: float32(v.Width), H: float32(v.Height)}, false)
			m.under.ToBottom()
		}
		if item != 0 {
			item.Remove()
			was.Release()
		}
	}
}

// mixed is what was put in a scene, in its order.
type mixed struct {
	keys   []string
	from   []motor.Source // the picture of each one
	items  []motor.Item
	shells []*shell     // of those that have a shape, or are there again without sound
	back   motor.Source // the colour behind them
	under  motor.Item
	color  string
}

func (m *mixed) clear(e *motor.Engine) {
	for i, it := range m.items {
		if it != 0 {
			e.Unseat(it)
			it.Remove()
		}
		if m.shells[i] != nil {
			m.shells[i].clear()
		}
	}
	if m.under != 0 {
		m.under.Remove()
		m.back.Release()
	}
	*m = mixed{}
}

// part is the picture of a take for a mix: as it comes, with all its detail, or, if it was moved or cut in its own scene, as it is
// seen there.
func (s *Studio) part(id string, p Place) motor.Source {
	o, t := s.open[id], s.set.take(id)
	if o == nil || o.src == 0 {
		return 0
	}
	if t != nil && t.Kind != KindWait && (len(t.Places) == 0 || p.Fit != FitHand && t.Back == "" && t.Places[0].onlyFits()) {
		return o.src
	}
	return o.scene.Source()
}

// framing puts the picture of a take that is not a mix in its place. With none, it is seen whole. On the engine's thread.
func (s *Studio) framing(o *one, t Take) {
	if len(t.Places) == 0 {
		if o.item == 0 {
			v := s.size()
			o.item, o.how = o.scene.Add(o.src, motor.Rect{W: float32(v.Width), H: float32(v.Height)}, false), 0
			s.sharpen(o)
			o.parts.clear(s.e)
		}
		return
	}
	s.arrange(o.scene, &o.parts, []string{t.ID}, t.Places, t.Back, func(string, Place) motor.Source { return o.src })
	if o.item != 0 {
		o.item.Remove()
		o.item = 0
	}
}

// SetPlaces moves and cuts the inputs of a take, or changes which ones a mix has, with the colour that is
// behind them. It is seen at once, also on air.
func (s *Studio) SetPlaces(id string, parts []string, places []Place, back string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.set.take(id)
	if t == nil {
		return ErrNotFound
	}
	next := *t
	next.Places, next.Back = places, back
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
	s.e.Do(func() {
		s.put(next)
		for _, m := range s.set.Takes { // those that show it may need its other picture
			if m.Kind == KindMix && slices.Contains(m.Parts, id) {
				s.put(m)
			}
		}
	})
	s.show()
	s.keep()
	return nil
}

// SetFit keeps how the next takes will be in the picture.
func (s *Studio) SetFit(fit string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.Contains(fits, fit) {
		return ErrInvalid
	}
	s.set.Fit = fit
	s.keep()
	return nil
}

// put takes the inputs of a take to where its settings say. On the engine's thread.
func (s *Studio) put(t Take) {
	o := s.open[t.ID]
	switch {
	case o == nil:
	case t.Kind == KindMix:
		s.arrange(o.scene, &o.parts, t.Parts, t.Places, t.Back, s.part)
		s.route()
	case t.Kind != KindWait:
		s.framing(o, t)
	}
}

// forgetTry closes the picture of TryPlaces. On the engine's thread.
func (s *Studio) forgetTry() {
	k := &s.draft
	k.tried.clear(s.e)
	k.try.Release()
	k.try = 0
}

// TryPlaces gives the picture of a take with its inputs in other places, for the window to show it. Nobody else sees it.
// Without id, no more. NewMix is one that has not been made yet.
func (s *Studio) TryPlaces(id string, parts []string, places []Place, back string) error {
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
	next.Places, next.Back = places, back
	if t.Kind == KindMix {
		next.Parts = parts
		if len(places) == 0 && len(parts) > 0 {
			return ErrInvalid
		}
	}
	if len(next.Places) > 0 { // a mix that has been emptied is seen in black
		if err := s.set.checkInputs(&next); err != nil {
			return err
		}
	}
	if len(next.Places) == 0 && t.Kind != KindMix { // as it comes
		next.Places = []Place{{Size: 100}}
	}
	if s.draft.try == 0 || s.draft.page != id {
		s.lookAt(0, motor.White)
		s.e.Do(func() { s.draft.try = motor.NewScene("places") })
		s.lookAt(s.draft.try.Source(), motor.Black)
		s.draft.page = id
	}
	s.e.Do(func() {
		if next.Kind == KindMix {
			s.arrange(s.draft.try, &s.draft.tried, next.Parts, next.Places, next.Back, s.part)
			return
		}
		s.arrange(s.draft.try, &s.draft.tried, []string{id}, next.Places, next.Back, func(string, Place) motor.Source {
			if o := s.open[id]; o != nil {
				return o.src
			}
			return 0
		})
	})
	return nil
}
