package estudio

import "time"

// hear is told how loud everything is, ten times a second. s.mu is held.
func (s *Studio) hear(db map[string]float32, now time.Time) {
	p, c := &s.pilot, &s.set.Auto.Cameras
	if p.mode != PilotCameras || p.held || c.Way == WayTime {
		return
	}
	if c.Way == WayBeat {
		top := float32(-200)
		for _, v := range db {
			top = max(top, v)
		}
		if p.ear.hits(float64(top), now) {
			p.cue = WayBeat
		}
		return
	}
	who := map[string]float64{}
	for _, v := range c.Voices {
		if d, ok := db[v.Mic]; ok {
			who[v.Mic] = float64(d)
		}
	}
	if x := p.ear.speaker(who, now); x != "" {
		p.cue = x
	}
}

// hears changes the camera when what was heard asks for it.
func (s *Studio) hears(now time.Time) bool {
	p, c := &s.pilot, &s.set.Auto.Cameras
	if p.mode != PilotCameras || p.now == nil || p.now.ad || p.cue == "" {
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
		id := c.voice(cue)
		if id == "" || id == p.now.id || !s.there(Entry{Take: id}) {
			return false
		}
		s.dropNext()
		p.next = &playing{Entry: Entry{Take: id}}
	}
	s.advance(now)
	return true
}
