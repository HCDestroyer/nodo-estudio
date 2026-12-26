package mixer_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"nodo/estudio/mixer"
	"nodo/estudio/mixer/sim"
)

type desk struct {
	mu     sync.Mutex
	st     mixer.State
	orders chan mixer.Order
	end    chan error
	stop   context.CancelFunc
}

func open(t *testing.T, address string) *desk {
	ctx, stop := context.WithCancel(context.Background())
	d := &desk{orders: make(chan mixer.Order, 8), end: make(chan error, 1), stop: stop}
	go func() {
		d.end <- mixer.Net(ctx, address, d.orders, func(s mixer.State) { d.mu.Lock(); d.st = s; d.mu.Unlock() })
	}()
	t.Cleanup(stop)
	return d
}

func (d *desk) until(t *testing.T, what string, f func(mixer.State) bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		d.mu.Lock()
		ok := f(d.st)
		d.mu.Unlock()
		if ok {
			return
		}
	}
	t.Fatalf("not in time: %s: %+v", what, d.st)
}

func TestTheMixerByTheNetwork(t *testing.T) {
	for _, lose := range []int{0, 4} { // a good network, and one that loses a packet of every four
		m, err := sim.Start("127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		m.Lose = lose
		d := open(t, m.Addr())
		d.until(t, "everything", func(s mixer.State) bool {
			return s.Model == "ATEM Mini Pro" && len(s.Inputs) == 7 && s.Program == 1 && s.Preview == 2 && s.Inputs[1] == mixer.Input{ID: 1, Name: "Camera 1", Camera: true} && s.Inputs[0].Kind == mixer.Black && s.Inputs[6].Kind == mixer.Still
		})
		d.orders <- mixer.Order{Do: mixer.Preview, Input: 3}
		d.orders <- mixer.Order{Do: mixer.Cut}
		d.until(t, "a cut", func(s mixer.State) bool { return s.Program == 3 && s.Preview == 1 })
		d.orders <- mixer.Order{Do: mixer.Auto}
		d.until(t, "the transition", func(s mixer.State) bool { return s.Moving })
		d.until(t, "its end", func(s mixer.State) bool { return !s.Moving && s.Program == 1 && s.Preview == 3 })
		d.orders <- mixer.Order{Do: mixer.Program, Input: 4}
		d.until(t, "straight to the air", func(s mixer.State) bool { return s.Program == 4 })
		d.orders <- mixer.Order{Do: mixer.Program, Input: 3010}
		d.until(t, "the still", func(s mixer.State) bool { return s.Program == 3010 })
		m.Press(2)
		d.until(t, "somebody at the mixer", func(s mixer.State) bool { return s.Program == 2 })
		m.Mute(true)
		if err := <-d.end; !errors.Is(err, mixer.ErrLost) {
			t.Errorf("unplugged: %v", err)
		}
		m.Close()
	}
}

func TestNoMixerThere(t *testing.T) {
	d := open(t, "127.0.0.1:9")
	if err := <-d.end; !errors.Is(err, mixer.ErrNone) {
		t.Errorf("%v", err)
	}
}
