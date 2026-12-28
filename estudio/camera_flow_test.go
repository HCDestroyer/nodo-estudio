//go:build windows

package estudio

import (
	"testing"
	"time"
)

func TestTheSoundOfACameraThatDoesNotCome(t *testing.T) {
	now := time.Now()
	// run looks once a second and says how many times the camera was opened again.
	run := func(f *flow, seconds int, seen bool, came func(i int) int) (again int) {
		for i := range seconds {
			now = now.Add(time.Second)
			if f.look(came(i), seen, now) {
				again++
			}
		}
		return again
	}
	never, always := func(int) int { return 0 }, func(i int) int { return 1 + i*20 }
	f := &flow{}
	if n := run(f, 60, true, never); n != soundTries || !f.lost(now) {
		t.Errorf("it never comes: opened %d times, lost %v", n, f.lost(now))
	}
	f = &flow{}
	if n := run(f, 4, true, never); n != 1 {
		t.Errorf("it did not come: opened %d times", n)
	}
	if n := run(f, 60, true, always); n != 0 || f.lost(now) || f.tries != 0 {
		t.Errorf("it came then: %d %+v", n, f)
	}
	stopped := f.came
	if n := run(f, 60, true, func(int) int { return stopped }); n != 0 || !f.lost(now) {
		t.Errorf("it stops on air: the picture was cut %d times", n)
	}
	if n := run(f, 60, false, func(int) int { return stopped }); n != soundTries {
		t.Errorf("it stops out of the air: opened %d times", n)
	}
	f = &flow{}
	run(f, 10, false, always)
	if n := run(f, 2, false, never); n != 0 || f.lost(now) {
		t.Errorf("another meter begins: %d", n)
	}
	// One that comes for an instant each time is not opened for ever.
	f, n := &flow{}, 0
	if n = run(f, 300, false, func(i int) int { return 1 + i/10 }); n > 300/int(soundFirm/time.Second)*soundTries {
		t.Errorf("it comes and goes: opened %d times", n)
	}
}
