package estudio

import "time"

// hear is told how loud everything is, ten times a second. s.mu is held.
func (s *Studio) hear(db map[string]float32, now time.Time) {
	if p, c := &s.pilot, s.plan(); c != nil && !p.held {
		if x := p.ear.listen(c, db, now); x != "" {
			p.cue = x
		}
	}
	if p := &s.deskPilot; p.on && !p.held {
		if x := p.ear.listen(&s.set.Auto.Mixer, db, now); x != "" {
			p.cue = x
		}
	}
}

// hears changes the camera when what was heard asks for it.
func (s *Studio) hears(now time.Time) bool {
	p, c := &s.pilot, s.plan()
	if c == nil || p.now == nil || p.now.ad {
		return false
	}
	on, wide := p.now.Entry, s.real(c.wide())
	tired := c.tired(now, p.now.began) && !on.same(wide) && s.there(wide)
	if p.cue == "" && !tired {
		return false
	}
	if now.Sub(p.now.began) < time.Duration(c.LeastSec)*time.Second {
		if c.Way == WayBeat {
			p.cue = ""
		}
		return false
	}
	cue := p.cue
	p.cue = ""
	if c.Way == WayVoice {
		e := wide
		if !tired {
			e = s.real(c.voice(cue))
		}
		if !e.some() || e.same(on) || !s.there(e) {
			return false
		}
		s.dropNext()
		p.next = &playing{Entry: e}
	}
	s.advance(now)
	return true
}
