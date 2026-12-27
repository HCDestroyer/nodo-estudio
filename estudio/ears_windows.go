package estudio

import (
	"slices"
	"time"

	"nodo/estudio/motor"
)

// way is where a sound goes now.
type way struct {
	set    bool
	quiet  bool // out of the program
	listen bool
	alone  bool      // kept out of the program by its way, not only by being muted
	awake  bool      // active only because someone listens to it
	then   time.Time // when the change is finished
}

// quietFor is how long a sound that is out of the program is kept out of it in both ways, when it begins or stops being
// listened to. The engine mutes by the time of the sound, and some of it was given in advance: without this wait a moment of
// a muted sound would be heard on air.
const quietFor = time.Second

// send takes a sound to the program, to the headphones, to both or to none, and says whether something is left for later. On
// the engine's thread.
func (w *way) send(src motor.Source, quiet, listen bool, now time.Time) bool {
	if src == 0 {
		return false
	}
	if !w.set || w.quiet != quiet || w.listen != listen {
		w.then = time.Time{}
		switch {
		case quiet && listen: // to be heard it cannot be muted: it is kept out of the program in another way
			src.Hear(motor.HearAlone)
			if !w.alone {
				src.SetMuted(true)
				w.then = now.Add(quietFor)
			} else {
				src.SetMuted(false)
			}
			w.alone = true
		case quiet:
			src.SetMuted(true)
			if w.alone {
				w.then = now.Add(quietFor)
			} else {
				src.Hear(motor.HearNothing)
			}
		default:
			how := motor.HearNothing
			if listen {
				how = motor.HearBoth
			}
			src.Hear(how)
			src.SetMuted(false)
			w.alone = false
		}
		w.set, w.quiet, w.listen = true, quiet, listen
	}
	if w.then.IsZero() || now.Before(w.then) {
		return !w.then.IsZero()
	}
	w.then = time.Time{}
	if listen {
		src.SetMuted(false)
	} else {
		src.Hear(motor.HearNothing)
		w.alone = false
	}
	return false
}

// wake keeps a source active while it is listened to: the engine only gives the headphones what is active.
func (w *way) wake(src motor.Source, on bool) {
	if src != 0 && w.awake != on {
		w.awake = on
		src.Active(on)
	}
}

// route takes every sound where it goes. On the engine's thread.
func (s *Studio) route() {
	now := time.Now()
	hears := s.set.Ears.Device != "" && !s.earsHeld
	out := map[string]bool{s.set.Program: true}
	if t := s.set.take(s.set.Program); t != nil {
		for i, p := range t.Parts {
			out[p] = out[p] || i >= len(t.Places) || !t.Places[i].Hidden
		}
	}
	later := false
	for id, o := range s.open {
		listen := hears && !o.dumb && (o.listen || s.set.Ears.Program && out[id] && !o.quiet)
		o.way.wake(o.src, listen && o.listen && !o.once)
		later = o.way.send(o.src, o.quiet, listen, now) || later
	}
	for _, c := range s.mics {
		later = c.way.send(c.src, c.quiet, hears && (c.listen || s.set.Ears.Program && !c.quiet), now) || later
	}
	s.earsLater = later
}

// tendEars stops listening while the headphones are taken by the program too. s.mu is held.
func (s *Studio) tendEars() {
	s.earsHeld = s.set.doubled(motor.DefaultSpeaker)
	s.e.Do(s.route)
}

// SetEars chooses the headphones and whether all that goes out is heard in them.
func (s *Studio) SetEars(e Ears) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(e.Device) > 300 || len(e.Name) > 200 || e.Device == "default" {
		return ErrInvalid
	}
	if e.Device == "" {
		e = Ears{}
		for i := range s.set.Mics {
			s.set.Mics[i].Listen = false
		}
		for i := range s.set.Takes {
			s.set.Takes[i].Listen = false
		}
		for _, o := range s.open {
			o.listen = false
		}
		for _, c := range s.mics {
			c.listen = false
		}
	}
	other := e.Device != s.set.Ears.Device
	s.set.Ears = e
	if other && e.Device != "" {
		s.e.Do(func() { motor.SetEars(motor.Device{ID: e.Device, Name: e.Name}) })
	}
	s.tendEars()
	s.keep()
	return nil
}

// Listen turns on or off hearing a sound in the headphones, also while it is muted or its take is not on air.
func (s *Studio) Listen(id string, on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if on && s.set.Ears.Device == "" {
		return ErrEars
	}
	if i := slices.IndexFunc(s.set.Mics, func(m Mic) bool { return m.ID == id }); i >= 0 {
		s.set.Mics[i].Listen = on
		s.mics[id].listen = on
	} else if t := s.set.take(id); t != nil && t.Sound && s.open[id] != nil {
		t.Listen = on
		s.open[id].listen = on
	} else {
		return ErrNotFound
	}
	s.tendEars()
	s.keep()
	return nil
}
