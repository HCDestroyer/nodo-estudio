package estudio

import (
	"log"
	"slices"
	"time"

	"nodo/estudio/motor"
)

// What the pilot can be doing.
const (
	PilotCameras = "cameras"
	PilotBoth    = "both" // the scenes and the cameras of the ATEM in the same list
	PilotChannel = "channel"
)

const (
	openAhead = 6 * time.Second  // a file is opened before its turn
	openMost  = 8 * time.Second  // and given up when it does not open
	tryAgain  = 10 * time.Second // when nothing can be played
)

// playing is what the pilot has on air, or is about to have.
type playing struct {
	Entry
	id    string // of the take, or of the file while it is open
	ad    bool
	began time.Time
	ends  time.Time // zero while it is not known
	asked time.Time // since when it is being opened
	still time.Time // since when it is stopped in its first picture
	ready bool      // that picture is there
	there bool      // the mixer gave its camera
}

// pilot changes the takes by itself. s.mu guards it.
type pilot struct {
	mode    string
	held    bool // someone took the control: it waits to be told to go on
	heldAt  time.Time
	now     *playing
	next    *playing
	back    *playing  // what was on air when it was interrupted, to go back to it
	backAt  time.Time // when that was
	turns   turns     // of the list or the cameras
	list    string    // of the channel, now
	since   time.Time // when its block began
	ads     int       // how many are left of this pause
	adAt    int
	adsDone time.Time
	due     bool // what comes has to go on air as soon as it is open
	failed  int  // in a row
	rest    time.Time
	looked  time.Time // the last time it looked for what comes
	slow    bool      // the disk of the last file does not answer
	skipped string
	ear     ear
	cue     string // what it heard: who speaks, or a beat
	closing map[string]time.Time
}

// PilotState is what the page shows of it.
type PilotState struct {
	Mode    string `json:"mode"`
	Held    bool   `json:"held"`
	Ads     bool   `json:"ads"`
	Take    string `json:"take"`
	Input   int    `json:"input"` // the camera of the ATEM
	Name    string `json:"name"`
	Next    string `json:"next"`
	NextID  string `json:"nextTake"`
	NextIn  int    `json:"nextInput"`
	Ends    int64  `json:"ends"` // in milliseconds; 0 when it has no end
	List    string `json:"list"`
	Block   int64  `json:"block"`   // when the next block begins
	Skipped string `json:"skipped"` // the last file that could not be played
}

func (p *pilot) state(a *Auto) *PilotState {
	c := &a.Channel
	if p.mode == "" && p.ads == 0 && (p.now == nil || !p.now.ad) {
		return nil
	}
	st := &PilotState{Mode: p.mode, Held: p.held, Skipped: p.skipped}
	if n := p.now; n != nil && !p.held {
		st.Take, st.Input, st.Name, st.Ads = n.Take, n.Input, n.Name, n.ad
		if !n.ends.IsZero() && (n.ad || p.mode == PilotCameras && a.Cameras.Way == WayTime || p.mode == PilotBoth && a.Both.Way == WayTime || p.mode == PilotChannel) {
			st.Ends = n.ends.UnixMilli()
		}
	}
	if p.next != nil {
		st.NextID, st.NextIn, st.Next = p.next.Take, p.next.Input, p.next.Name
	}
	if p.mode == PilotChannel {
		if l := c.list(p.list); l != nil {
			st.List = l.Name
		}
		if n := c.next(time.Now()); !n.IsZero() {
			st.Block = n.Unix()
		}
	}
	return st
}

// SetAuto keeps how it has to be. What is on air stays until its end.
func (s *Studio) SetAuto(a Auto) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.set
	next.Auto = a
	if err := next.checkAuto(); err != nil {
		return err
	}
	next.Auto.On = s.set.Auto.On
	s.set.Auto = next.Auto
	s.pilot.turns.order, s.deskPilot.turns.order, s.deskPilot.next = nil, nil, 0
	s.dropNext()
	if p := &s.deskPilot; p.on {
		if m := s.plan(); m != nil && m.usesMixer() || !s.set.Auto.Mixer.ready() {
			s.stopDeskPilot()
		} else if s.set.Auto.Mixer.Way != WayVoice && p.input != 0 {
			p.next = s.deskChoose(p.input)
		}
	}
	s.keep()
	return nil
}

// Pilot starts to change by itself, in one way or the other; with none, it stops.
func (s *Studio) Pilot(mode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.startPilot(mode)
}

func (s *Studio) startPilot(mode string) error {
	p, a := &s.pilot, &s.set.Auto
	switch mode {
	case "":
	case PilotCameras:
		if !a.Cameras.ready() {
			return ErrEmpty
		}
	case PilotBoth:
		if !a.Both.ready() {
			return ErrEmpty
		}
		if a.Both.usesMixer() {
			s.stopDeskPilot() // two hands on the same thing
		}
	case PilotChannel:
		if s.set.Auto.Channel.empty() {
			return ErrEmpty
		}
	default:
		return ErrInvalid
	}
	s.stopPilot()
	p.ear, p.cue = ear{}, ""
	p.mode, p.turns, p.adsDone, p.skipped = mode, turns{at: -1}, time.Now(), ""
	if mode == PilotChannel {
		p.list, p.since = a.Channel.now(time.Now())
	}
	a.On = mode == PilotChannel
	if s.set.Doing.Cameras = ""; mode == PilotCameras || mode == PilotBoth {
		s.set.Doing.Cameras = mode
	}
	s.keep()
	return nil
}

func (c *Channel) empty() bool {
	return !slices.ContainsFunc(c.Lists, func(l List) bool { return len(l.Items) > 0 })
}

// stopPilot leaves the control to the person. A file does not stay on air alone: the waiting screen comes.
func (s *Studio) stopPilot() {
	p := &s.pilot
	s.dropNext()
	if s.set.take(s.set.Program) == nil {
		_ = s.goTo("wait", false)
	}
	for _, x := range []*playing{p.now, p.back} {
		s.drop(x)
	}
	p.mode, p.held, p.now, p.back, p.ads, p.failed, p.rest, p.turns = "", false, nil, nil, 0, 0, time.Time{}, turns{at: -1}
}

// PilotNext goes to what comes next without waiting; PilotOn goes on after someone took the control.
func (s *Studio) PilotNext() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p := &s.pilot; p.now != nil && !p.held {
		s.advance(time.Now())
	}
}

func (s *Studio) PilotOn() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p := &s.pilot; p.held {
		p.held = false
		s.comeBack(time.Now())
	}
}

// PlayAds interrupts what is on air for a pause; or ends the pause.
func (s *Studio) PlayAds(on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, now := &s.pilot, time.Now()
	if !on {
		if p.now != nil && p.now.ad {
			s.dropNext()
			p.ads, p.adsDone = 0, now
			s.comeBack(now)
		}
		return nil
	}
	if len(s.set.Auto.Ads.Items) == 0 {
		return ErrEmpty
	}
	if p.now != nil && p.now.ad && !p.held {
		return nil
	}
	if p.held || p.now == nil || p.now.id != s.set.Program { // it was by hand
		if p.back == nil {
			s.drop(p.now)
		}
		if p.held && p.back != nil {
			s.drop(p.back) // it goes back to what the person chose
		}
		p.back = &playing{Entry: Entry{Take: s.set.Program}, id: s.set.Program}
	} else {
		s.interrupt(now)
	}
	p.held, p.now = false, nil
	s.dropNext()
	p.ads = s.set.Auto.Ads.Count
	s.advance(now)
	return nil
}

// interrupt keeps what is on air as it is, a video in the very picture where it was.
func (s *Studio) interrupt(now time.Time) {
	p := &s.pilot
	if p.now == nil {
		return
	}
	p.back, p.backAt = p.now, now
	if o := s.open[p.now.id]; p.now.File != "" && o != nil {
		s.e.Do(func() { o.src.Active(true); o.src.Pause(true) })
	}
}

// comeBack goes back to what was interrupted, or to what comes next.
func (s *Studio) comeBack(now time.Time) {
	p := &s.pilot
	b, was := p.back, p.now
	p.back = nil
	if b == nil || s.open[b.id] == nil {
		if p.mode == "" {
			s.stopPilot()
			return
		}
		s.advance(now)
		return
	}
	if err := s.goTo(b.id, s.pilotCuts()); err != nil {
		return
	}
	if b.Input != 0 {
		b.began, b.there, b.still = now, false, time.Time{}
		_ = s.turnDesk(b.Input, true)
	}
	s.drop(was)
	s.dropNext()
	if b.File != "" {
		s.e.Do(func() { o := s.open[b.id]; o.src.Pause(false); o.src.Active(false) })
	}
	if !b.ends.IsZero() && !p.backAt.IsZero() {
		b.ends = b.ends.Add(now.Sub(p.backAt))
	}
	p.now, p.backAt = b, time.Time{}
	if p.mode == "" {
		p.now = nil
	}
}

// byHand is called before a person changes what is on air.
func (s *Studio) byHand(id string) {
	p := &s.pilot
	if p.held {
		p.heldAt = time.Now()
	}
	if p.now == nil || p.held || id == p.now.id {
		return
	}
	if p.now.ad {
		ad := p.now
		s.dropNext()
		p.ads, p.adsDone, p.now = 0, time.Now(), nil
		s.drop(ad)
	} else {
		s.interrupt(time.Now())
		p.now = nil
	}
	s.dropNext()
	if p.held, p.heldAt = p.mode != "", time.Now(); !p.held {
		p.back = nil
	}
}

func (s *Studio) pilotCuts() bool {
	if c := s.plan(); c != nil {
		return c.Cut
	}
	return !s.set.Auto.Channel.Fade
}

// drop closes a file once nothing shows it.
func (s *Studio) drop(x *playing) {
	if x == nil || x.File == "" || x.id == "" {
		return
	}
	if s.pilot.closing == nil {
		s.pilot.closing = map[string]time.Time{}
	}
	s.pilot.closing[x.id] = time.Now().Add(time.Duration(s.set.FadeMs)*time.Millisecond + time.Second)
}

// dropNext forgets what was to come. It keeps its turn: it is chosen again.
func (s *Studio) dropNext() {
	p := &s.pilot
	if n := p.next; n != nil && n.ad {
		p.adAt--
		p.ads++
	} else if n != nil && p.turns.at >= 0 {
		p.turns.at--
	}
	s.drop(p.next)
	p.next, p.due = nil, false
}

// flyer looks after the pilot ten times a second.
func (s *Studio) fly() {
	defer s.ended.Done()
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-s.stop:
			return
		case now := <-t.C:
			s.mu.Lock()
			s.steer(now)
			s.steerDesk(now)
			s.followReplay(now)
			s.mu.Unlock()
		}
	}
}

func (s *Studio) steer(now time.Time) {
	p := &s.pilot
	for id, at := range p.closing {
		if now.After(at) && s.set.Program != id {
			delete(p.closing, id)
			s.e.Do(func() { s.closeTake(id) })
		}
	}
	if p.held {
		s.goAgain(now)
		return
	}
	if p.mode == "" && p.now == nil && p.ads == 0 || s.waitsReplay(now) {
		return
	}
	if s.hears(now) {
		return
	}
	if p.mode == PilotChannel {
		c := &s.set.Auto.Channel
		if list, since := c.now(now); list != p.list || !since.Equal(p.since) {
			p.list, p.since, p.turns = list, since, turns{at: -1}
			s.dropNext()
			live := p.now != nil && p.now.Take != "" && p.now.Seconds == 0 // it has no end of its own
			if (c.Exact || live || p.now == nil) && (p.now == nil || !p.now.ad) {
				s.advance(now)
				return
			}
			if p.back != nil { // after the pause comes the new block
				s.drop(p.back)
				p.back = nil
			}
		}
	}
	if now.Before(p.rest) {
		return
	}
	n := p.now
	if n == nil {
		s.advance(now)
		return
	}
	if s.set.Program != n.id { // it lost its picture, and the waiting screen came
		if o := s.open[n.id]; n.Take != "" && o != nil && o.good() && n.ends.IsZero() {
			_ = s.goTo(n.id, false)
			return
		}
		if n.Take == "" || !n.ends.IsZero() {
			s.advance(now)
		}
		return
	}
	if s.followDesk(n, now) {
		s.hold(now)
		return
	}
	if p.due {
		s.advance(now)
		return
	}
	left, known := s.left(n, now)
	if !known {
		return
	}
	if left <= 0 {
		s.advance(now)
		return
	}
	if p.next == nil && now.Sub(p.looked) > 2*time.Second {
		p.looked = now
		p.next = s.choose(now.Add(left))
	}
	if early := p.next != nil && p.next.Input != 0; left < openAhead && (!early || left < deskEarly) {
		s.openNext(now)
		s.getReady(now)
	}
}

func (o *one) good() bool { return o.src == 0 || o.seen && o.lostAt.IsZero() }

// left is how much of what is on air is left, if that can be known.
func (s *Studio) left(n *playing, now time.Time) (time.Duration, bool) {
	if !n.video() {
		if n.ends.IsZero() {
			return 0, false
		}
		if o := s.open[n.id]; n.Take != "" && o != nil && !o.good() && now.Sub(o.lostAt) > 2*time.Second && s.plan() != nil {
			return 0, true // without a picture it does not wait for its time
		}
		return n.ends.Sub(now), true
	}
	o := s.open[n.id]
	if o == nil {
		return 0, true
	}
	var state int
	var at, long int64
	s.e.Do(func() { state, at, long = o.src.Media(), o.src.Time(), o.src.Length() })
	on := now.Sub(n.began)
	if on > 400*time.Millisecond && (state == motor.MediaEnded || state == motor.MediaError || state == motor.MediaStopped) {
		if state == motor.MediaError || on < time.Second && long == 0 {
			s.cannot(n)
		}
		return 0, true
	}
	if long <= 0 || at <= 0 {
		if on > openMost {
			s.cannot(n)
			return 0, true
		}
		return 0, false
	}
	left := time.Duration(long-at) * time.Millisecond
	if n.ends.IsZero() {
		n.ends = now.Add(left)
	}
	if on > n.stuck(long) { // it does not move and does not end
		s.cannot(n)
		return 0, true
	}
	if s.set.Auto.Channel.Fade {
		left -= time.Duration(s.set.FadeMs) * time.Millisecond // it leaves while it still moves
	}
	return max(left, time.Millisecond), true
}

// stuck is much more than a video of that length can last.
func (n *playing) stuck(long int64) time.Duration {
	most := time.Duration(long)*time.Millisecond*5/4 + 15*time.Second
	if !n.ends.IsZero() {
		most = max(most, n.ends.Sub(n.began)+15*time.Second)
	}
	return most
}

func (s *Studio) cannot(n *playing) {
	if s.pilot.failed++; n.File == "" { // a camera that the mixer did not give
		return
	}
	log.Printf("the file %q cannot be played", n.Name)
	s.pilot.skipped = n.Name
}
