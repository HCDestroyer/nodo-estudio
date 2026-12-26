package estudio

import "time"

// pace tells how many pictures came late in the last seconds. What happened before, as when the program was opening its
// takes, is not told for ever.
type pace struct {
	seen [11]struct{ frames, lagged uint32 } // one a second
	n    int
	at   time.Time
}

func (p *pace) look(now time.Time, frames, lagged uint32) {
	if now.Sub(p.at) < time.Second {
		return
	}
	p.at = now
	if p.n == len(p.seen) {
		copy(p.seen[:], p.seen[1:])
		p.n--
	}
	p.seen[p.n].frames, p.seen[p.n].lagged = frames, lagged
	p.n++
}

// late is a percentage. The counts go round, so only their differences are used.
func (p *pace) late() float64 {
	if p.n < 4 {
		return 0
	}
	a, b := p.seen[0], p.seen[p.n-1]
	if b.frames == a.frames {
		return 0
	}
	return round1(min(100, float64(b.lagged-a.lagged)*100/float64(b.frames-a.frames)))
}
