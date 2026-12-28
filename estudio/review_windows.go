package estudio

import (
	"context"
	"math"
	"slices"
	"time"

	"nodo/estudio/machine"
	"nodo/estudio/uplink"
)

// Results of a check.
const (
	CheckBusy = "busy"
	CheckOK   = "ok"
	CheckWarn = "warn" // it can go on air
	CheckBad  = "bad"  // it cannot
)

// Check is one of the things looked at before going on air. The page puts the words.
type Check struct {
	ID    string   `json:"id"`
	State string   `json:"state"`
	Why   string   `json:"why,omitempty"`
	About []string `json:"about,omitempty"` // takes, sounds or connections
	Value float64  `json:"value,omitempty"`
}

// Review is the last look at everything before the air.
type Review struct {
	Checks  []Check `json:"checks"`
	At      int64   `json:"at"`
	Running bool    `json:"running"`
	gives   map[string]float64
	turn    int
}

const measureFor = 6 * time.Second

// Check looks at everything the air needs. What takes long goes on by itself; the state tells it.
func (s *Studio) Check() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.review.Running || s.air != nil {
		return
	}
	s.review.Checks = []Check{s.checkCameras(), s.checkSound(), {ID: "server", State: CheckBusy}, {ID: "connections", State: CheckBusy}, s.checkCard(), s.checkDisk()}
	if n := s.nodo.state(); n != nil {
		s.review.Checks = append(s.review.Checks, n.check())
	}
	if c, bad := s.checkMixerSound(); bad {
		s.review.Checks = append(s.review.Checks, c)
	}
	s.review.At, s.review.Running = time.Now().Unix(), true
	s.review.turn++
	if s.opt.Host != nil {
		go s.checkHost(s.review.turn)
	}
	t, err := parseAddress(s.set.Output.Address)
	if err != nil {
		why := "address"
		if s.set.Output.Address == "" {
			why = "none"
		}
		s.review.Checks[2] = Check{ID: "server", State: CheckBad, Why: why}
		s.review.Checks[3] = Check{ID: "connections", State: CheckOK, Why: "unknown", Value: float64(s.onNets())}
		s.review.Running = false
		return
	}
	var r *road
	if t.kind == "srtla" {
		if r, err = s.takeRoad(t); err != nil {
			s.review.Checks[2] = Check{ID: "server", State: CheckBad, Why: "open"}
			s.review.Running = false
			return
		}
		s.warm, s.roadAt = r, time.Now()
	}
	go s.checkRoad(t, r)
}

func (s *Studio) onNets() int {
	n := 0
	for _, x := range s.nets {
		if x.Use != uplink.UseOff {
			n++
		}
	}
	return n
}

// check says which destinations open with the air.
func (n *NodoState) check() Check {
	c := Check{ID: "platforms", State: CheckWarn}
	for _, t := range n.Targets {
		if !t.Off {
			c.Value++
		}
	}
	switch {
	case n.Trouble != "":
		c.Why = n.Trouble
	case n.Alone:
		c.State, c.Why = CheckOK, "alone"
	case c.Value == 0:
		c.Why = "none"
	default:
		c.State = CheckOK
	}
	return c
}

// checkRoad sees whether the server answers, and how much the connections give.
func (s *Studio) checkRoad(t target, r *road) {
	server, nets := Check{ID: "server", State: CheckOK}, Check{ID: "connections", State: CheckOK, Why: "unknown"}
	var got []uplink.Capacity
	switch t.kind {
	case "rtmp", "hls":
		if dial(t.server) != nil {
			server.State, server.Why = CheckBad, "silent"
		}
	case "srt":
		server.Why = "unknown" // it only answers to a stream
	case "udp", "rtp":
		server.Why = "mute"
	case "srtla":
		for i := 0; i < 40 && !r.s.Status().Connected; i++ {
			time.Sleep(100 * time.Millisecond)
		}
		if !r.s.Status().Connected {
			server.State, server.Why = CheckBad, "silent"
			break
		}
		s.mu.Lock()
		s.setCheck(server)
		s.mu.Unlock()
		got, _ = r.s.Measure(context.Background(), measureFor)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.review.Running { // the settings changed meanwhile
		return
	}
	nets.Value = float64(s.onNets())
	if len(got) > 0 {
		total := 0.0
		s.review.gives = map[string]float64{}
		for _, c := range got {
			total += c.Mbps
			s.review.gives[c.ID] = round1(c.Mbps)
		}
		nets.Why, nets.Value = "", round1(total)
		if need := float64(s.set.Output.Kbps+audioKbps) / 1000; total < need*1.3 {
			nets.State, nets.Why = CheckWarn, "tight"
		}
	}
	if s.onNets() == 0 {
		nets = Check{ID: "connections", State: CheckBad, Why: "none"}
	}
	s.setCheck(server)
	s.setCheck(nets)
	s.review.Running = false
}

// checkHost looks at what Windows may do in the middle of the program. It tells only what is worth doing something about.
func (s *Studio) checkHost(turn int) {
	h := s.opt.Host()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.review.turn == turn && s.air == nil {
		s.review.Checks = append(append([]Check(nil), s.review.Checks...), hostChecks(h, s.nets)...)
	}
}

// hostChecks: a connection that is paid by what it carries is only told about with a phone or with several, as on the
// street. With the cable of an office it does not matter.
func hostChecks(h machine.Host, nets []uplink.Path) (out []Check) {
	if h.Battery {
		out = append(out, Check{ID: "power", State: CheckWarn, Value: float64(h.Percent)})
	}
	if h.Restart {
		out = append(out, Check{ID: "updates", State: CheckWarn})
	}
	var free []string
	used, phone := 0, false
	for _, n := range nets {
		if n.Use == uplink.UseOff {
			continue
		}
		used++
		phone = phone || n.Kind == uplink.KindMobile
		if slices.Contains(h.Free, n.ID) {
			free = append(free, n.ID)
		}
	}
	if len(free) > 0 && (used > 1 || phone) {
		out = append(out, Check{ID: "data", State: CheckWarn, About: free})
	}
	return out
}

func (s *Studio) setCheck(c Check) {
	next := append([]Check(nil), s.review.Checks...) // the old one may be on its way to the page
	for i := range next {
		if next[i].ID == c.ID {
			next[i] = c
		}
	}
	s.review.Checks = next
}

func (s *Studio) checkCameras() Check {
	c := Check{ID: "cameras", State: CheckOK}
	for _, t := range s.set.Takes {
		if t.Kind == KindWait || t.Kind == KindMix {
			continue
		}
		c.Value++
		if o := s.open[t.ID]; o != nil && (!o.seen || !o.lostAt.IsZero()) {
			c.State, c.Why = CheckWarn, "dark"
			c.About = append(c.About, t.ID)
			if t.ID == s.set.Program {
				c.State = CheckBad
			}
		}
	}
	if c.Value == 0 {
		c.State, c.Why = CheckWarn, "none"
	}
	return c
}

const lately = 20 * time.Second

func (s *Studio) checkSound() Check {
	c := Check{ID: "sound", State: CheckOK}
	s.level.mu.Lock()
	defer s.level.mu.Unlock()
	any, heard := false, false
	look := func(id string, muted bool) {
		if muted {
			return
		}
		any = true
		heard = heard || time.Since(s.level.heard[id]) < lately
		if time.Since(s.level.loud[id]) < lately {
			c.About = append(c.About, id)
		}
	}
	var gone []string
	for _, m := range s.set.Mics {
		look(m.ID, m.Muted || m.Volume == 0)
	}
	for _, t := range s.set.Takes {
		if t.Sound {
			look(t.ID, t.Muted || t.Volume == 0)
			if o := s.open[t.ID]; o != nil && !t.Muted && o.flow.lost(time.Now()) {
				gone = append(gone, t.ID)
			}
		}
	}
	switch {
	case len(gone) > 0:
		c.State, c.Why, c.About = CheckWarn, "gone", gone
	case !any:
		c.State, c.Why = CheckWarn, "none"
	case !heard:
		c.State, c.Why = CheckWarn, "silent"
	case len(c.About) > 0:
		c.State, c.Why = CheckWarn, "loud"
	}
	return c
}

func (s *Studio) checkCard() Check {
	c := Check{ID: "card", State: CheckOK}
	if s.encoder == "obs_x264" {
		c.State, c.Why = CheckWarn, "processor"
	}
	if h := s.e.Health(); h.FrameMs > 800/float64(s.video.FPS) {
		c.State, c.Why = CheckWarn, "busy"
	}
	return c
}

// checkDisk tells how many hours of recording fit.
func (s *Studio) checkDisk() Check {
	c := Check{ID: "disk", State: CheckOK}
	c.Value = math.Floor(free(s.folder())/float64(s.recordKbps()+192)/125/360) / 10
	switch {
	case !s.set.Output.RecordOnAir:
		c.Why = "off"
	case c.Value < 0.5:
		c.State, c.Why = CheckWarn, "full"
	case c.Value < 3:
		c.State, c.Why = CheckWarn, "tight"
	}
	return c
}
