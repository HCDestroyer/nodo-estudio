package estudio

import (
	"log"
	"time"
)

// Doing is what the studio was doing: it stays in the settings while it does it, so that the next start knows whether the
// one before was cut.
type Doing struct {
	Air     bool   `json:"air,omitempty"`
	Record  bool   `json:"record,omitempty"`
	Cameras string `json:"pilot,omitempty"` // changing cameras by itself, and how
	Mixer   bool   `json:"mixer,omitempty"` // the ones of the ATEM too
}

func (d Doing) any() bool { return d.Air || d.Record }

// WasLive tells whether the settings of a file say that it was on air or recording when it ended.
func WasLive(path string) bool {
	s, err := Load(path)
	return err == nil && s.Doing.any() // a copy never goes live by itself
}

// doing writes down a change of it. s.mu is held.
func (s *Studio) doing(f func(*Doing)) {
	was := s.set.Doing
	if f(&s.set.Doing); s.set.Doing != was {
		s.keep()
	}
}

// pictureMost is how long a start waits for the picture of what was on air: people would see it black.
const pictureMost = 4 * time.Second

// ComeBack goes on with what was cut: on air, recording, and changing cameras.
func (s *Studio) ComeBack() error {
	s.mu.Lock()
	d := s.cut
	s.cut = Doing{}
	s.mu.Unlock()
	if !d.any() {
		return nil
	}
	for began := time.Now(); time.Since(began) < pictureMost; time.Sleep(50 * time.Millisecond) {
		s.mu.Lock()
		o := s.open[s.set.Program]
		ready := o == nil || o.src == 0 || o.seen
		s.mu.Unlock()
		if ready {
			break
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if d.Mixer && !s.deskPilot.on {
		_ = s.startDeskPilot()
	}
	if d.Cameras != "" && s.pilot.mode == "" {
		_ = s.startPilot(d.Cameras)
	}
	var err error
	if d.Air && s.air == nil {
		err = s.startAir()
	}
	if d.Record && s.rec == nil {
		if e := s.startRecording(); e != nil {
			s.notice = "recording"
		}
	}
	log.Printf("back after a cut: %+v, %v", d, err)
	if err != nil {
		s.notice = "back failed"
	} else if s.notice == "" {
		s.notice = "back"
	}
	return err
}

// LeaveCut is for who does not want to go on with it.
func (s *Studio) LeaveCut() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cut = Doing{}
	s.doing(func(d *Doing) { *d = Doing{} })
}

// Beats counts the turns of the loop that looks after everything. When it stands still, the program is frozen.
func (s *Studio) Beats() uint64 { return s.beats.Load() }
