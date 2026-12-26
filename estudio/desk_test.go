package estudio

import (
	"context"
	"errors"
	"testing"
	"time"

	"nodo/estudio/mixer"
	"nodo/estudio/mixer/sim"
)

func soon(t *testing.T, what string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatalf("not in time: %s", what)
}

func TestTheNameFollowsTheCameraOfTheMixer(t *testing.T) {
	m, err := sim.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { m.Close() }()
	set := defaults()
	set.Takes = append([]Take{{ID: "a", Name: "ATEM", Kind: KindCamera, Device: "x", Title: "Todos", Volume: 100,
		Mixer: &Mixer{By: ByNet, Address: m.Addr(), Names: map[int]MixerName{1: {Title: " Lucía ", Subtitle: "Conductora"}, 3: {}}}}}, set.Takes...)
	if err := set.check(&set.Takes[0]); err != nil || set.Takes[0].Mixer.Names[1].Title != "Lucía" || len(set.Takes[0].Mixer.Names) != 1 {
		t.Fatalf("%v %+v", err, set.Takes[0].Mixer)
	}
	set.Program = "a"
	for i := range set.Graphics {
		set.Graphics[i].On = set.Graphics[i].Follow
	}
	stop := make(chan struct{})
	defer close(stop)
	d := newDesk(nil)
	d.use(set.Takes[0].Mixer)
	go d.run(stop)
	title := func() string {
		if g := set.drawn(time.Now(), time.Now().Add(-time.Hour), d.chosen(), nil); len(g) == 1 {
			return g[0].Title
		}
		return ""
	}
	soon(t, "the name of its camera", func() bool { return title() == "Lucía" })
	if err := d.order(mixer.Order{Do: mixer.Program, Input: 77}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a camera it does not have: %v", err)
	}
	if err := d.order(mixer.Order{Do: mixer.Program, Input: 2}); err != nil {
		t.Fatal(err)
	}
	soon(t, "one with no name of its own", func() bool { return title() == "Todos" })
	if err := d.mix("take", 3010); err != nil {
		t.Fatal(err)
	}
	soon(t, "the still, with the camera before it ready", func() bool { p, v := m.Now(); return p == 3010 && v == 2 })
	m.Press(1)
	soon(t, "somebody at the mixer", func() bool { return title() == "Lucía" })

	at := m.Addr()
	m.Close()
	soon(t, "it is unplugged", func() bool { return !d.state(&set.Takes[0]).On })
	if err := d.order(mixer.Order{Do: mixer.Cut}); !errors.Is(err, ErrDesk) {
		t.Errorf("an order to nobody: %v", err)
	}
	if m, err = sim.Start(at); err != nil {
		t.Fatal(err)
	}
	soon(t, "it is back", func() bool { return d.state(&set.Takes[0]).On })
	d.use(nil)
	soon(t, "it is let go", func() bool { return !d.state(&set.Takes[0]).On })
}

func TestTheMixerByUSBIsAnotherProcess(t *testing.T) {
	ended := make(chan struct{}, 1)
	d := newDesk(func(ctx context.Context, orders <-chan mixer.Order, tell func(mixer.State)) error {
		tell(mixer.State{Model: "ATEM Mini", Program: 1, Inputs: []mixer.Input{{ID: 1, Name: "Camera 1", Camera: true}}})
		<-ctx.Done()
		ended <- struct{}{}
		return ctx.Err()
	})
	take := &Take{Mixer: &Mixer{By: ByUSB}}
	d.use(take.Mixer)
	stop := make(chan struct{})
	go d.run(stop)
	soon(t, "it is there", func() bool { return d.state(take).On })
	close(stop)
	select {
	case <-ended:
	case <-time.After(3 * time.Second):
		t.Error("it does not end with the studio")
	}
}

func TestTheAddressOfTheMixer(t *testing.T) {
	for in, ok := range map[string]bool{" 10.0.0.5 ": true, "10.0.0.5:9910": true, "": false, "atem": false, "0.0.0.0": false, "10.0.0": false} {
		if err := (&Mixer{By: ByNet, Address: in}).check(); (err == nil) != ok {
			t.Errorf("%q: %v", in, err)
		}
	}
}
