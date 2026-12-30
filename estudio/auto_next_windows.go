package estudio

import (
	"os"
	"sync"
	"time"
)

// entries is where the pilot takes from.
func (s *Studio) entries() ([]Entry, bool) {
	p, a := &s.pilot, &s.set.Auto
	if c := s.plan(); c != nil {
		return c.Steps, c.Random
	}
	if l := a.Channel.list(p.list); p.mode == PilotChannel && l != nil {
		return l.Items, l.Random
	}
	return nil, false
}

// choose says what goes at a moment; nil when there is nothing that can.
func (s *Studio) choose(when time.Time) *playing {
	p, ads := &s.pilot, &s.set.Auto.Ads
	if p.mode == PilotChannel && p.ads == 0 && ads.EveryMin > 0 && len(ads.Items) > 0 && p.list != "" && when.Sub(p.adsDone) >= time.Duration(ads.EveryMin)*time.Minute {
		p.ads = ads.Count
	}
	for p.ads > 0 && len(ads.Items) > 0 {
		e := ads.Items[p.adAt%len(ads.Items)]
		p.adAt++
		p.ads--
		p.adsDone = when
		if s.there(e) {
			return &playing{Entry: e, ad: true}
		}
		if p.slow {
			break
		}
	}
	p.ads = 0
	if p.back != nil {
		return nil
	}
	cams := s.plan()
	if cams != nil && cams.Way == WayVoice { // only at the beginning
		for _, e := range cams.faces() {
			if e = s.real(e); s.there(e) {
				return &playing{Entry: e}
			}
		}
		return nil
	}
	items, chance := s.entries()
	n := len(items)
	for range n {
		e := s.real(items[p.turns.next(n, chance)])
		if cams != nil && n > 1 && p.now != nil && e.Take == p.now.id && (e.Input == p.now.Input || e.Input == 0) {
			continue
		}
		if s.there(e) {
			return &playing{Entry: e}
		}
		if e.File != "" && p.slow { // the others are surely there too
			break
		}
	}
	return nil
}

// there says whether something can be put on air now.
func (s *Studio) there(e Entry) bool {
	if e.Take != "" || e.Input != 0 {
		o := s.open[e.Take]
		return o != nil && o.good() && (e.Input == 0 || s.desk.has(e.Input))
	}
	ok, slow := reach(e.File)
	if s.pilot.slow = slow; !ok {
		s.pilot.skipped = e.Name
	}
	return ok
}

var reaching sync.Map

// reach says whether a file is there. A disk of the network that went away may take long to answer: the studio does not
// wait for it.
func reach(path string) (ok, slow bool) {
	if _, busy := reaching.LoadOrStore(path, true); busy {
		return false, true
	}
	got := make(chan bool, 1)
	go func() {
		st, err := os.Stat(path)
		reaching.Delete(path)
		got <- err == nil && !st.IsDir()
	}()
	select {
	case ok = <-got:
		return ok, false
	case <-time.After(300 * time.Millisecond):
		return false, true
	}
}

// openNext opens the file that comes, to have it ready.
func (s *Studio) openNext(now time.Time) {
	n := s.pilot.next
	if n == nil || n.id != "" {
		return
	}
	if n.File != "" && !n.video() && !s.photos.soon(n.File) {
		if n.asked.IsZero() {
			n.asked = now
		}
		return
	}
	n.asked = now
	if n.File == "" {
		n.id = n.Take
		return
	}
	n.id = "roll-" + random(8)
	t := Take{ID: n.id, Name: n.Name, Kind: KindVideo, File: n.File, Sound: true, Volume: 100}
	if !n.video() {
		t.Kind, t.Sound = KindImage, false
	}
	s.e.Do(func() {
		s.openTake(t)
		if n.video() {
			s.open[n.id].src.Active(true) // or it would not open until it is on air
		}
	})
}

// settle is what going back to the first picture takes at least: meanwhile there is none, and on air it would be seen.
const settle = 200 * time.Millisecond

// getReady stops the file that comes in its first picture. It says whether it is there.
func (s *Studio) getReady(now time.Time) bool {
	n := s.pilot.next
	if n == nil || n.id == "" {
		return false
	}
	if n.Input != 0 {
		return s.readyDesk(n, now)
	}
	if n.ready || n.File == "" {
		return true
	}
	if o := s.open[n.id]; o != nil {
		s.e.Do(func() {
			w, _ := o.src.Size()
			switch {
			case !n.still.IsZero():
				n.ready = w > 0 && now.Sub(n.still) > settle || now.Sub(n.still) > 2*time.Second
			case w == 0:
			case n.video():
				o.src.Pause(true)
				o.src.Seek(0) // now, that nobody sees it
				n.still = now
			default:
				n.ready = true
			}
		})
	}
	return n.ready
}

// advance puts on air what comes next. A file that is still opening is waited for, with the last picture of the one before.
func (s *Studio) advance(now time.Time) {
	p := &s.pilot
	if p.next == nil {
		p.next = s.choose(now)
	}
	n := p.next
	if n == nil {
		if p.back != nil || p.mode == "" { // the pause is over
			s.comeBack(now)
			return
		}
		if s.plan() != nil && p.now != nil && s.set.Program == p.now.id { // the others have no picture: this one stays
			p.now.ends = now.Add(time.Duration(max(p.now.Seconds, 1)) * time.Second)
			return
		}
		was := p.now
		p.now, p.rest = nil, now.Add(tryAgain)
		if p.mode == PilotChannel && p.list == "" {
			p.rest = now.Add(time.Second)
		}
		_ = s.goTo("wait", s.pilotCuts())
		s.drop(was)
		return
	}
	s.openNext(now)
	if n.File != "" || n.Input != 0 {
		most := openMost
		if n.Input != 0 {
			most = deskMost
		}
		if !s.getReady(now) {
			if now.Sub(n.asked) < most {
				p.due = true
				if p.now == nil {
					p.now = &playing{Entry: Entry{Take: s.set.Program}, id: s.set.Program, ends: now}
				}
				return
			}
			s.cannot(n)
			s.drop(n)
			p.next, p.due = nil, false // its turn is over
			if p.failed > 20 {
				p.failed, p.rest = 0, now.Add(tryAgain)
			}
			return
		}
	}
	was := p.now
	if err := s.goTo(n.id, s.pilotCuts()); err != nil {
		p.next, p.due = nil, false
		return
	}
	if n.video() {
		s.e.Do(func() { o := s.open[n.id]; o.src.Pause(false); o.src.Active(false) })
	}
	p.now, p.next, p.due, p.looked = n, nil, false, time.Time{}
	n.began, n.still = now, time.Time{}
	if n.Input != 0 {
		_ = s.turnDesk(n.Input, s.pilotCuts())
	}
	c := s.plan()
	switch {
	case c != nil && c.Way == WayBeat && !n.ad:
		n.ends = now.Add(beatMost)
	case c != nil && c.Way == WayVoice && !n.ad:
	case c != nil && !n.ad:
		n.ends = now.Add(c.stay(max(n.Seconds, 1)))
	case n.Seconds > 0:
		n.ends = now.Add(time.Duration(n.Seconds) * time.Second)
	}
	if !n.video() || was == nil || was.ends.IsZero() || now.Sub(was.began) > 2*time.Second {
		p.failed = 0
	}
	if was != nil && was.id != n.id {
		s.drop(was)
	}
}
