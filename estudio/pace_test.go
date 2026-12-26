package estudio

import (
	"testing"
	"time"
)

func TestPaceForgets(t *testing.T) {
	var p pace
	now, frames, lagged := time.Unix(100, 0), ^uint32(0)-100, uint32(0) // it goes round
	step := func(bad uint32) {
		now, frames, lagged = now.Add(time.Second), frames+30, lagged+bad
		p.look(now, frames, lagged)
		p.look(now.Add(300*time.Millisecond), frames+9, lagged+9) // too soon
	}
	for range 3 {
		step(15)
	}
	if p.late() != 0 {
		t.Error("it spoke too soon")
	}
	for range 3 {
		step(15)
	}
	if p.late() != 50 {
		t.Errorf("%v", p.late())
	}
	for range 11 {
		step(0)
	}
	if p.late() != 0 {
		t.Errorf("it does not forget: %v", p.late())
	}
}
