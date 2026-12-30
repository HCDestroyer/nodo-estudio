package estudio

import "time"

// deskPilot changes the cameras of the ATEM by itself. It is apart from the pilot of the scenes. s.mu guards it.
type deskPilot struct {
	on     bool
	held   bool // someone took the control
	heldAt time.Time
	input  int       // what it put on air
	began  time.Time // when
	ends   time.Time // zero without a time of its own
	told   time.Time // the last time the mixer was told
	there  bool      // the mixer did it
	next   int
	turns  turns
	ear    ear
	cue    string
}

// DeskPilotState is what the page shows of it.
type DeskPilotState struct {
	Held  bool  `json:"held"`
	Wait  bool  `json:"wait"` // the mixer does not answer
	Input int   `json:"input"`
	Next  int   `json:"next"`
	Ends  int64 `json:"ends"` // in milliseconds; 0 when it has no end
}

func (s *Studio) deskPilotState() *DeskPilotState {
	p := &s.deskPilot
	if !p.on {
		return nil
	}
	_, _, on := s.desk.look()
	st := &DeskPilotState{Held: p.held, Wait: !on, Input: p.input, Next: p.next}
	if !p.ends.IsZero() && !p.held && s.set.Auto.Mixer.Way == WayTime {
		st.Ends = p.ends.UnixMilli()
	}
	return st
}

// What the page asks of it.
const (
	DeskOn   = "on"
	DeskOff  = "off"
	DeskNext = "next"
	DeskGo   = "go" // on, after someone took the control
)

// DeskPilot starts it, stops it, or tells it to go on.
func (s *Studio) DeskPilot(do string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := &s.deskPilot
	now := time.Now()
	switch do {
	case DeskOn:
		return s.startDeskPilot()
	case DeskOff:
		s.stopDeskPilot()
		s.keep()
	case DeskNext:
		if p.on && !p.held {
			s.deskAdvance(now, 0)
		}
	case DeskGo:
		if p.on && p.held {
			p.held = false
			s.deskAdvance(now, 0)
		}
	default:
		return ErrInvalid
	}
	return nil
}

func (s *Studio) startDeskPilot() error {
	c := &s.set.Auto.Mixer
	if !c.ready() {
		return ErrEmpty
	}
	if s.set.deskTake() == nil {
		return ErrDesk
	}
	if m := s.plan(); m != nil && m.usesMixer() { // two hands on the same thing
		s.stopPilot()
		s.set.Doing.Cameras = ""
	}
	s.deskPilot = deskPilot{on: true, turns: turns{at: -1}}
	s.set.Doing.Mixer = true
	s.keep()
	return nil
}

func (s *Studio) stopDeskPilot() {
	s.deskPilot = deskPilot{}
	s.set.Doing.Mixer = false
}

// steerDesk looks after it ten times a second.
func (s *Studio) steerDesk(now time.Time) {
	p, c := &s.deskPilot, &s.set.Auto.Mixer
	if !p.on {
		return
	}
	on, moving, ok := s.desk.look()
	if !ok {
		p.input, p.there = 0, false // it begins again when the mixer is back
		return
	}
	if p.held {
		if on.at.After(p.heldAt) {
			p.heldAt = on.at
		}
		if c.BackSec > 0 && now.Sub(p.heldAt) >= time.Duration(c.BackSec)*time.Second {
			p.held = false
			s.deskAdvance(now, 0)
		}
		return
	}
	if p.input == 0 {
		s.deskAdvance(now, 0)
		return
	}
	switch {
	case s.desk.byHand(p.began):
		p.held, p.heldAt, p.input, p.next = true, now, 0, 0
		return
	case on.input == p.input:
		p.there = true
	case p.there || !moving && now.Sub(p.began) > deskMost:
		p.held, p.heldAt, p.input, p.next = true, now, 0, 0
		return
	case !moving && now.Sub(p.told) > deskAnew:
		p.told = now
		_ = s.turnDesk(p.input, true)
	}
	long := now.Sub(p.began)
	if c.Way != WayTime {
		cue := p.cue
		if long < time.Duration(c.LeastSec)*time.Second {
			if c.Way == WayBeat {
				p.cue = ""
			}
			return
		}
		p.cue = ""
		switch {
		case c.Way == WayBeat && (cue != "" || long > beatMost):
			s.deskAdvance(now, 0)
		case c.Way == WayVoice && p.input != c.WideInput && c.tired(now, p.began):
			s.deskAdvance(now, c.WideInput)
		case c.Way == WayVoice && cue != "":
			if n := c.voice(cue).Input; n != 0 && n != p.input {
				s.deskAdvance(now, n)
			}
		}
		return
	}
	if !now.Before(p.ends) {
		s.deskAdvance(now, 0)
	}
}

// deskAdvance puts a camera on air: this one or, with 0, the one that comes.
func (s *Studio) deskAdvance(now time.Time, input int) {
	p, c := &s.deskPilot, &s.set.Auto.Mixer
	on := s.desk.chosen().input
	seconds := 0
	if input == 0 {
		if input = p.next; c.Way == WayVoice {
			if f := c.faces(); len(f) > 0 {
				input = f[0].Input
			}
		}
		if input == 0 || !s.desk.has(input) || input == on {
			input = s.deskChoose(on)
		}
	}
	if input == 0 { // no other one is there: this one stays
		p.input, p.began, p.ends, p.there = on, now, now.Add(time.Second), true
		return
	}
	for _, e := range c.Steps {
		if e.Input == input {
			seconds = e.Seconds
			break
		}
	}
	p.input, p.began, p.told, p.there, p.next = input, now, now, false, 0
	p.ends = now.Add(c.stay(max(seconds, 1)))
	_ = s.turnDesk(input, c.Cut)
	if c.Way != WayVoice {
		p.next = s.deskChoose(input)
	}
}

// deskChoose says which camera comes after one; 0 when there is no other.
func (s *Studio) deskChoose(on int) int {
	c := &s.set.Auto.Mixer
	for range c.Steps {
		if e := c.Steps[s.deskPilot.turns.next(len(c.Steps), c.Random)]; e.Input != on && s.desk.has(e.Input) {
			return e.Input
		}
	}
	return 0
}
