package estudio

import (
	"context"
	"log"
	"slices"
	"sync"
	"time"
)

// SetButtons keeps the panel of buttons and the link that tells which of ReelStore's are on.
func (s *Studio) SetButtons(b []Button, reel string) error {
	b, err := checkButtons(b)
	if err != nil {
		return err
	}
	if reel != "" {
		kind, base := reelLink(reel)
		if kind != "c" {
			return ErrReel
		}
		reel = base
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.set.Buttons, s.set.Reel = b, reel
	s.keep()
	return nil
}

// Press does what a button says. It answers when it is done, or at the first wait: the rest goes on by itself.
func (s *Studio) Press(id string) error {
	s.mu.Lock()
	i := slices.IndexFunc(s.set.Buttons, func(b Button) bool { return b.ID == id })
	if i < 0 {
		s.mu.Unlock()
		return ErrNotFound
	}
	if s.pressed[id] {
		s.mu.Unlock()
		return ErrBusy
	}
	steps := slices.Clone(s.set.Buttons[i].Steps)
	long := slices.ContainsFunc(steps, func(t Step) bool { return t.Do == StepWait })
	if long {
		if s.pressed == nil {
			s.pressed = map[string]bool{}
		}
		s.pressed[id] = true
	}
	s.mu.Unlock()
	done := func() {
		if long {
			s.mu.Lock()
			delete(s.pressed, id)
			s.mu.Unlock()
		}
	}
	for n, t := range steps {
		if t.Do == StepWait {
			go func() {
				defer done()
				for _, t := range steps[n:] {
					if err := s.step(t); err != nil {
						log.Printf("a button stopped at %s: %v", t.Do, err)
						return
					}
				}
			}()
			return nil
		}
		if err := s.step(t); err != nil {
			done()
			return err
		}
	}
	done()
	return nil
}

func (s *Studio) step(t Step) error {
	switch t.Do {
	case StepTake:
		return s.Go(t.ID, t.Kind == "cut")
	case StepGo:
		return s.Go("", t.Kind == "cut")
	case StepGraphic:
		on := t.Kind == "show"
		if t.Kind == "" {
			s.mu.Lock()
			g := s.set.graphic(t.ID)
			on = g != nil && !g.On
			s.mu.Unlock()
		}
		return s.ShowGraphic(t.ID, on)
	case StepPlay:
		return s.Play(t.ID, t.Kind, t.N, -1)
	case StepAgain:
		s.mu.Lock()
		playing, r, id := s.replays.busy != "", s.set.Replay, s.bestReplay()
		s.mu.Unlock()
		if playing {
			s.StopReplay()
			return nil
		}
		return s.Again(id, r.Last, r.Speed)
	case StepAds:
		s.mu.Lock()
		p := &s.pilot
		on := p.now != nil && p.now.ad && !p.held
		s.mu.Unlock()
		return s.PlayAds(!on)
	case StepMic:
		return s.mute(t.ID, t.Kind)
	case StepRecord:
		s.mu.Lock()
		on := s.rec != nil
		s.mu.Unlock()
		if on {
			s.StopRecording()
			return nil
		}
		return s.StartRecording()
	case StepPilot:
		s.mu.Lock()
		mode := t.Kind
		if mode == PilotMixer {
			do := DeskOn
			if s.deskPilot.on {
				do = DeskOff
			}
			s.mu.Unlock()
			return s.DeskPilot(do)
		}
		if s.pilot.mode == mode {
			mode = ""
		}
		s.mu.Unlock()
		return s.Pilot(mode)
	case StepLink:
		ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		link := t.URL
		if t.Kind == linkReel {
			var err error
			if link, err = showOrHide(ctx, link); err != nil {
				return err
			}
		}
		defer s.reel.hurry()
		return call(ctx, link, nil)
	case StepWait:
		select {
		case <-s.stop:
			return ErrBusy
		case <-time.After(time.Duration(t.N) * 100 * time.Millisecond):
		}
		return nil
	}
	return ErrInvalid
}

// mute turns a microphone off, on, or the other way around.
func (s *Studio) mute(id, how string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.set.Mics {
		if m := &s.set.Mics[i]; m.ID == id {
			m.Muted = how == "off" || how == "" && !m.Muted
			s.e.Do(func() { s.mics[id].apply(*m) })
			s.tendEars()
			s.keep()
			return nil
		}
	}
	return ErrNotFound
}

// lit are the buttons whose thing is on now. s.mu is held.
func (s *Studio) lit() []string {
	out := []string{}
	for _, b := range s.set.Buttons {
		t := b.Steps[0]
		on := false
		switch t.Do {
		case StepTake:
			on = s.set.Program == t.ID
		case StepGraphic:
			g := s.set.graphic(t.ID)
			on = g != nil && g.On
		case StepAgain:
			on = s.replays.busy != ""
		case StepAds:
			on = s.pilot.now != nil && s.pilot.now.ad && !s.pilot.held
		case StepMic: // lit is that it is heard
			on = slices.ContainsFunc(s.set.Mics, func(m Mic) bool { return m.ID == t.ID && !m.Muted })
		case StepRecord:
			on = s.rec != nil
		case StepPilot:
			on = s.pilot.mode == t.Kind || t.Kind == PilotMixer && s.deskPilot.on
		case StepPlay:
			g := s.set.graphic(t.ID)
			on = t.Kind == "clock" && g != nil && g.Watch != nil && g.Watch.On
		case StepLink:
			on = s.reel.lit(s.set.Reel, t.URL)
		}
		if on || s.pressed[b.ID] {
			out = append(out, b.ID)
		}
	}
	return out
}

// reel follows an overlay of ReelStore: which of its layers are seen and where it wants the program.
type reel struct {
	mu   sync.Mutex
	base string // the link that is followed
	ctl  *reelView
	outs map[string]*reelView // by the link of what is seen
	soon chan struct{}
}

func (r *reel) hurry() {
	select {
	case r.soon <- struct{}{}:
	default:
	}
}

func (r *reel) lit(base, link string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return base != "" && r.base == base && r.ctl.lit(base, link)
}

// followReel asks how the overlay is, more often while it is on the picture. With nobody answering, the last thing known
// stays: the page of the overlay goes on by itself too.
func (s *Studio) followReel() {
	defer s.ended.Done()
	r := &s.reel
	failed := 0
	for {
		wait := 3 * time.Second
		s.mu.Lock()
		base, outs := s.set.Reel, []string{}
		for _, g := range s.set.Graphics {
			if kind, o := reelLink(g.URL); g.Kind == GraphicWeb && g.On && kind == "o" {
				outs = append(outs, o)
			}
		}
		s.mu.Unlock()
		if base != "" {
			if len(outs) > 0 {
				wait = 400 * time.Millisecond
			}
			if s.askReel(base, outs) {
				failed = 0
			} else {
				failed++
				wait = min(time.Duration(failed)*time.Second, 10*time.Second)
			}
		}
		select {
		case <-s.stop:
			return
		case <-r.soon:
		case <-time.After(wait):
		}
	}
}

func (s *Studio) askReel(base string, outs []string) bool {
	r := &s.reel
	ctx, stop := context.WithTimeout(context.Background(), 4*time.Second)
	defer stop()
	var v reelView
	if call(ctx, base+"/state", &v) != nil {
		return false
	}
	r.mu.Lock()
	if r.base != base {
		r.base, r.outs = base, map[string]*reelView{}
	}
	r.ctl = &v
	old := []string{}
	for _, o := range outs {
		if x := r.outs[o]; x == nil || x.ID == v.ID && x.Rev != v.Rev {
			old = append(old, o)
		}
	}
	r.mu.Unlock()
	for _, o := range old { // where things are only changes when it is edited
		x := &reelView{}
		if call(ctx, o+"/state", x) == nil {
			r.mu.Lock()
			r.outs[o] = x
			r.mu.Unlock()
		}
	}
	return true
}

// hole is where the overlay that is on the picture wants the program, in percent of the picture. s.mu is held.
func (s *Studio) hole() (z reelZone, ok bool) {
	r := &s.reel
	r.mu.Lock()
	defer r.mu.Unlock()
	if s.set.Reel == "" || r.base != s.set.Reel {
		return z, false
	}
	for _, g := range s.set.Graphics {
		if g.Kind != GraphicWeb || !g.On {
			continue
		}
		_, o := reelLink(g.URL)
		if z, ok = reelWindow(r.outs[o], r.ctl); ok {
			k := float64(g.Size) / 100 // the page may be smaller than the picture
			z.X, z.Y = (100-float64(g.Size))*g.X/100+z.X*k, (100-float64(g.Size))*g.Y/100+z.Y*k
			z.W, z.H = z.W*k, z.H*k
			return z, true
		}
	}
	return z, false
}

// bestReplay is the camera whose replay is wanted: the one on air, or the first with something. s.mu is held.
func (s *Studio) bestReplay() string {
	if s.replays.rings[s.set.Program] != nil {
		return s.set.Program
	}
	for _, id := range s.set.Replay.Sources {
		if s.replays.rings[id] != nil {
			return id
		}
	}
	return ""
}
