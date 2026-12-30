package estudio

import (
	"math/rand/v2"
	"slices"
	"time"
)

// The studio changes cameras by itself in three ways, each with its own plan: from one scene to another, from one camera of the
// ATEM to another, or both in the same list. The one of the ATEM goes on its own, whatever scene is on air: it works the same
// with the scenes changed by hand, by themselves or by the channel.

// PilotMixer is the pilot of the ATEM, for the buttons.
const PilotMixer = "mixer"

const (
	backMost = 600 // seconds
	restMost = 120
)

// tidy leaves the numbers of a plan where they can be.
func (c *Cameras) tidy() {
	if c.Way != WayBeat && c.Way != WayVoice {
		c.Way = WayTime
	}
	if c.LeastSec == 0 {
		c.LeastSec = 3
	}
	c.LeastSec = clamp(c.LeastSec, 1, 30)
	c.BackSec, c.RestSec = clamp(c.BackSec, 0, backMost), clamp(c.RestSec, 0, restMost)
}

// only leaves out of a plan what is not for it: the cameras of the mixer or the scenes.
func (c *Cameras) only(scenes, mixer bool) {
	wrong := func(e Entry) bool { return e.Input != 0 && !mixer || e.Input == 0 && !scenes }
	c.Steps = slices.DeleteFunc(slices.Clone(c.Steps), wrong)
	if c.Steps == nil {
		c.Steps = []Entry{}
	}
	c.Voices = slices.DeleteFunc(c.Voices, func(v Voice) bool { return wrong(Entry{Take: v.Take, Input: v.Input}) })
	if wrong(Entry{Take: c.Wide, Input: c.WideInput}) {
		c.Wide, c.WideInput = "", 0
	}
}

// usesMixer says whether a plan moves the ATEM.
func (c *Cameras) usesMixer() bool {
	if c.Way == WayVoice {
		return c.WideInput != 0 || slices.ContainsFunc(c.Voices, func(v Voice) bool { return v.Input != 0 })
	}
	return slices.ContainsFunc(c.Steps, func(e Entry) bool { return e.Input != 0 })
}

// wide is where everyone is seen.
func (c *Cameras) wide() Entry { return Entry{Take: c.Wide, Input: c.WideInput} }

// faces is where each one is seen, the wide one first.
func (c *Cameras) faces() []Entry {
	out := []Entry{}
	if w := c.wide(); w.some() {
		out = append(out, w)
	}
	for _, v := range c.Voices {
		out = append(out, Entry{Take: v.Take, Input: v.Input})
	}
	return out
}

// tired says whether the same one has been speaking for so long that everyone is shown for a moment.
func (c *Cameras) tired(now, began time.Time) bool {
	return c.Way == WayVoice && c.RestSec > 0 && c.wide().some() && now.Sub(began) >= time.Duration(c.RestSec)*time.Second
}

// stay is how long something is seen. With Vary, three tenths more or less: it does not look like a machine.
func (c *Cameras) stay(seconds int) time.Duration {
	d := time.Duration(seconds) * time.Second
	if c.Vary {
		d = max(d*time.Duration(70+rand.IntN(61))/100, time.Second)
	}
	return d
}

func (e Entry) some() bool { return e.Take != "" || e.File != "" || e.Input != 0 }

// same says whether two are the same picture.
func (e Entry) same(o Entry) bool { return e.Take == o.Take && e.Input == o.Input && e.File == o.File }

// turns gives the places of a list one after another, or by chance without repeating until all have come out.
type turns struct {
	at    int
	order []int
}

func (t *turns) next(n int, chance bool) int {
	t.at = (t.at + 1) % n
	if !chance {
		return t.at
	}
	if len(t.order) != n || t.at == 0 {
		last := -1
		if len(t.order) == n {
			last = t.order[n-1]
		}
		if t.order = rand.Perm(n); n > 1 && t.order[0] == last { // not twice the same
			t.order[0], t.order[n-1] = t.order[n-1], t.order[0]
		}
	}
	return t.order[t.at]
}

// plan is the one of the way in which the pilot changes cameras; nil when it does another thing. s.mu is held.
func (s *Studio) plan() *Cameras {
	switch s.pilot.mode {
	case PilotCameras:
		return &s.set.Auto.Cameras
	case PilotBoth:
		return &s.set.Auto.Both
	}
	return nil
}

// ---- the cameras of the mixer in the list of the scenes ----

const (
	deskEarly = 400 * time.Millisecond // the mixer is told a moment before its scene goes on air
	deskPass  = 250 * time.Millisecond // what its picture takes to get here after it changes
	deskAnew  = time.Second            // it is told again when it does not do it
	deskMost  = 4 * time.Second        // and then it was somebody
)

// real says what an entry is now: the cameras of the mixer are seen in its scene.
func (s *Studio) real(e Entry) Entry {
	if e.Input != 0 {
		if t := s.set.deskTake(); t != nil {
			e.Take = t.ID
		}
	}
	return e
}

// turnDesk puts a camera on air in the mixer, if it is not there.
func (s *Studio) turnDesk(input int, cut bool) error {
	s.desk.mu.Lock()
	s.desk.ours = input
	s.desk.mu.Unlock()
	if s.desk.chosen().input == input {
		return nil
	}
	if cut {
		return s.desk.mix("take", input)
	}
	return s.desk.mix("fade", input)
}

// readyDesk says whether the mixer already gives the camera that comes. While its scene is not the one on air it changes
// before, not to be seen; if it is, that change is the one that everybody waits for.
func (s *Studio) readyDesk(n *playing, now time.Time) bool {
	if s.set.Program == n.id {
		return true
	}
	if c := s.desk.chosen(); c.input == n.Input {
		return now.Sub(c.at) > deskPass
	}
	if n.still.IsZero() || now.Sub(n.still) > deskAnew {
		n.still = now
		_ = s.turnDesk(n.Input, true)
	}
	return false
}

// followDesk sees whether somebody changed the camera at the mixer: it is the same as changing the scene by hand.
func (s *Studio) followDesk(n *playing, now time.Time) (hand bool) {
	if n.Input == 0 || s.set.Program != n.id {
		return false
	}
	c, moving, on := s.desk.look()
	switch {
	case !on:
		return false
	case s.desk.byHand(n.began):
		return true
	case c.input == n.Input:
		n.there = true
		return false
	case n.there:
		return true
	case moving || now.Sub(n.began) < deskMost:
		if now.Sub(n.began) > deskAnew && n.still.IsZero() {
			n.still = now
			_ = s.turnDesk(n.Input, true)
		}
		return false
	}
	return true
}

// hold leaves the control to whoever took it.
func (s *Studio) hold(now time.Time) {
	p := &s.pilot
	if p.now != nil {
		s.interrupt(now)
		p.now = nil
	}
	s.dropNext()
	p.held, p.heldAt = true, now
}

// again goes on by itself some time after the last thing that was done by hand, if it was asked to.
func (s *Studio) goAgain(now time.Time) {
	p, c := &s.pilot, s.plan()
	if c == nil || c.BackSec == 0 {
		return
	}
	if at := s.desk.chosen().at; c.usesMixer() && at.After(p.heldAt) {
		p.heldAt = at
	}
	if s.aired.After(p.heldAt) {
		p.heldAt = s.aired
	}
	if now.Sub(p.heldAt) < time.Duration(c.BackSec)*time.Second {
		return
	}
	s.drop(p.back)
	on := Entry{Take: s.set.Program}
	p.held, p.back, p.now = false, nil, &playing{Entry: on, id: s.set.Program, ends: now}
	s.advance(now)
}
