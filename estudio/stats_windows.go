package estudio

import (
	"math"
	"os"
	"sync"
	"time"

	"nodo/estudio/machine"
)

// Stats is what the bar of numbers shows. It is measured only when a page asks for it.
type Stats struct {
	Ready   bool           `json:"ready"` // the computer was already measured
	Machine machine.Sample `json:"machine"`
	FPS     float64        `json:"fps"`     // pictures drawn each second
	DrawMs  float64        `json:"drawMs"`  // what it takes to draw one
	LostPct float64        `json:"lostPct"` // % of the air that never got out
	RecMB   float64        `json:"recMB"`   // the file of the recording
	RecLeft float64        `json:"recLeft"` // hours of recording that fit in the disk, or -1
}

type counts struct {
	mu     sync.Mutex
	meter  machine.Meter
	at     time.Time
	frames uint32
	lagged uint32
	fps    float64
}

// Stats measures the computer, the program and what it sends.
func (s *Studio) Stats() Stats {
	k := &s.counts
	k.mu.Lock()
	defer k.mu.Unlock()
	var st Stats
	st.Machine, st.Ready = k.meter.Look()
	h, now := s.e.Health(), time.Now()
	if past := now.Sub(k.at); past >= machine.Least {
		if past < time.Minute {
			k.fps = float64(h.Frames-k.frames-min(h.Lagged-k.lagged, h.Frames-k.frames)) / past.Seconds()
		}
		k.at, k.frames, k.lagged = now, h.Frames, h.Lagged
	}
	st.FPS, st.DrawMs, st.RecLeft = round1(k.fps), round1(h.FrameMs), -1

	s.mu.Lock()
	defer s.mu.Unlock()
	if a := s.air; a != nil && a.dropped > 0 {
		st.LostPct = math.Ceil(1000*float64(a.dropped)/float64(a.sent+a.dropped)) / 10
	}
	if r := s.rec; r != nil {
		if f, err := os.Stat(r.file); err == nil {
			st.RecMB = float64(f.Size()) / 1e6
			if sec := time.Since(r.since).Seconds(); sec > 20 && st.RecMB > 1 {
				st.RecLeft = round1(free(s.folder()) / 1e6 / (st.RecMB / sec) / 3600)
			}
		}
	}
	return st
}
