package estudio

import (
	"math"
	"sync"
	"time"

	"nodo/estudio/motor"
)

// levels is how loud everything is, for the page.
type levels struct {
	mu    sync.Mutex
	now   map[string]float32   // dB by take or microphone
	heard map[string]time.Time // the last time there was something to hear
	loud  map[string]time.Time // the last time it was too much
}

const (
	audible = -55
	tooLoud = -1
	// levelsFall is how many times the same levels are sent: a meter of the page falls 30 dB a second, from 0 to -60.
	levelsFall = 25
)

// listen measures ten times a second. It never waits for the studio: with the studio busy, that measure is missed.
func (s *Studio) listen() {
	defer s.ended.Done()
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	s.level.mu.Lock()
	s.level.heard, s.level.loud = map[string]time.Time{}, map[string]time.Time{}
	s.level.mu.Unlock()
	for {
		var now time.Time
		select {
		case <-s.stop:
			return
		case now = <-t.C:
		}
		if !s.mu.TryLock() {
			continue
		}
		meters := map[string]*motor.Meter{}
		for id, o := range s.open {
			if o.meter != nil {
				meters[id] = o.meter
			}
		}
		for id, c := range s.mics {
			meters[id] = c.meter
		}
		got := make(map[string]float32, len(meters))
		s.level.mu.Lock()
		for id, m := range meters {
			v := m.Peak()
			got[id] = float32(math.Round(float64(max(v, -100)*10)) / 10)
			if v > audible {
				s.level.heard[id] = now
			}
			if v > tooLoud {
				s.level.loud[id] = now
			}
		}
		s.level.now = got
		s.level.mu.Unlock()
		if len(got) > 0 {
			s.hear(got, now)
		}
		s.mu.Unlock()
	}
}

// Levels of every sound, in dB. The map is not changed any more.
func (s *Studio) Levels() map[string]float32 {
	s.level.mu.Lock()
	defer s.level.mu.Unlock()
	return s.level.now
}
