//go:build windows

package estudio

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"nodo/estudio/mixer/sim"
)

func TestPlans(t *testing.T) {
	s := Settings{Takes: []Take{{ID: "a"}, {ID: "b"}}, Mics: []Mic{{ID: "m"}, {ID: "n"}}}
	mixed := []Entry{{Take: "a", Seconds: 3}, {Input: 2, Seconds: 0, Name: "x"}, {Take: "gone", Seconds: 1}}
	voices := func() []Voice { return []Voice{{Mic: "m", Take: "a"}, {Mic: "n", Take: "b", Input: 3}} }
	for _, c := range []*Cameras{&s.Auto.Cameras, &s.Auto.Mixer, &s.Auto.Both} {
		*c = Cameras{Steps: slices.Clone(mixed), Voices: voices(), Wide: "a", WideInput: 1, BackSec: 99999, RestSec: -1}
	}
	s.Auto.Channel.Lists = []List{{ID: "l", Name: "L", Items: slices.Clone(mixed)[:2]}}
	if err := s.checkAuto(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what          string
		c             Cameras
		steps, voices int
		wide          int
		mixer         bool
	}{{"scenes", s.Auto.Cameras, 1, 1, 0, false}, {"mixer", s.Auto.Mixer, 1, 1, 1, true}, {"both", s.Auto.Both, 2, 2, 1, true}} {
		if len(c.c.Steps) != c.steps || len(c.c.Voices) != c.voices || c.c.WideInput != c.wide || c.c.Wide != "" || c.c.usesMixer() != c.mixer || c.c.BackSec != backMost || c.c.RestSec != 0 {
			t.Errorf("%s: %+v", c.what, c.c)
		}
	}
	if n := len(s.Auto.Channel.Lists[0].Items); n != 1 {
		t.Error("the channel has no cameras of the mixer:", n)
	}
	if e := s.Auto.Both.Steps[1]; e != (Entry{Input: 2, Seconds: 1}) {
		t.Errorf("%+v", e)
	}
	now := time.Now()
	c := Cameras{Way: WayVoice, RestSec: 10, WideInput: 1}
	if c.tired(now, now.Add(-9*time.Second)) || !c.tired(now, now.Add(-10*time.Second)) {
		t.Error("it is not the time to show everyone")
	}
	if c.WideInput = 0; c.tired(now, now.Add(-time.Hour)) {
		t.Error("there is no wide one to go to")
	}
	c.Vary = true
	low, high := time.Hour, time.Duration(0)
	for range 2000 {
		d := c.stay(10)
		low, high = min(low, d), max(high, d)
	}
	if low < 7*time.Second || high > 13*time.Second || high-low < 4*time.Second || c.stay(1) < time.Second {
		t.Error("the times:", low, high)
	}
	turn, last := turns{at: -1}, -1
	for range 50 {
		seen := map[int]bool{}
		for range 5 {
			i := turn.next(5, true)
			if i == last {
				t.Fatal("twice the same")
			}
			seen[i], last = true, i
		}
		if len(seen) != 5 {
			t.Fatal("one did not come out:", seen)
		}
	}
}

// pictured makes the take of the mixer count as one with picture, for there is no card in the tests.
func pictured(s *Studio, id string) {
	s.mu.Lock()
	s.open[id].src = 0
	s.mu.Unlock()
}

type autoDesk struct {
	t    *testing.T
	s    *Studio
	m    *sim.Mixer
	desk string
	a, b string
	// what went by, one of each change
	scenes []string
	inputs []int
	pairs  []string // what is really seen
}

func withDesk(t *testing.T) *autoDesk {
	s := engine(t, defaults())
	m, err := sim.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	d := &autoDesk{t: t, s: s, m: m}
	k, err := s.AddTake(Take{Name: "ATEM", Kind: KindCamera, Device: "none:none", Mixer: &Mixer{By: ByNet, Address: m.Addr()}})
	if err != nil {
		t.Fatal(err)
	}
	d.desk = k.ID
	for i, p := range []*string{&d.a, &d.b} {
		k, err := s.AddTake(Take{Name: "c", Kind: KindImage, File: paint(t, color.RGBA{uint8(i * 200), 90, 0, 255})})
		if err != nil {
			t.Fatal(err)
		}
		*p = k.ID
	}
	pictured(s, d.desk)
	soon(t, "the mixer and the pictures", func() bool { st := s.State(); return st.Mixer.On && st.Has[d.a] && st.Has[d.b] })
	return d
}

// look writes down what goes by for some time.
func (d *autoDesk) look(long time.Duration) {
	d.scenes, d.inputs, d.pairs = nil, nil, nil
	last := func(l []string) string {
		if len(l) == 0 {
			return ""
		}
		return l[len(l)-1]
	}
	names := map[string]string{d.a: "a", d.b: "b", "wait": "wait"}
	for end := time.Now().Add(long); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		in, _ := d.m.Now()
		p := d.s.State().Program
		if p != last(d.scenes) {
			d.scenes = append(d.scenes, p)
		}
		if len(d.inputs) == 0 || d.inputs[len(d.inputs)-1] != in {
			d.inputs = append(d.inputs, in)
		}
		x := names[p]
		if p == d.desk {
			x = string(rune('0' + in))
		}
		if x != last(d.pairs) {
			d.pairs = append(d.pairs, x)
		}
	}
}

func (d *autoDesk) set(f func(*Auto)) {
	d.t.Helper()
	a := d.s.State().Auto
	f(&a)
	if err := d.s.SetAuto(a); err != nil {
		d.t.Fatal(err)
	}
}

// The mixer changes by itself while the scenes also do, and a hand on one does not stop the other.
func TestTheMixerChangesOnItsOwn(t *testing.T) {
	d := withDesk(t)
	s := d.s
	if err := s.DeskPilot(DeskOn); err != ErrEmpty {
		t.Fatal("without cameras:", err)
	}
	d.set(func(a *Auto) {
		a.Cameras = Cameras{Cut: true, Steps: []Entry{{Take: d.a, Seconds: 1}, {Take: d.b, Seconds: 1}}}
		a.Mixer = Cameras{Cut: true, BackSec: 2, Steps: []Entry{{Input: 1, Seconds: 1}, {Input: 2, Seconds: 1}, {Input: 77, Seconds: 1}, {Input: 3, Seconds: 1}}}
	})
	if err := s.DeskPilot(DeskOn); err != nil {
		t.Fatal(err)
	}
	if err := s.Pilot(PilotCameras); err != nil {
		t.Fatal(err)
	}
	d.look(7 * time.Second)
	if len(d.scenes) < 5 || slices.Contains(d.scenes, d.desk) || len(d.inputs) < 5 {
		t.Errorf("scenes %d, cameras %v", len(d.scenes), d.inputs)
	}
	for i := 2; i < len(d.inputs); i++ { // 1 2 3 1 2 3, without the one that the mixer does not have
		if d.inputs[i] != d.inputs[i-1]%3+1 {
			t.Fatal("not in their order:", d.inputs)
		}
	}
	if x := s.State().DeskPilot; x == nil || x.Held || x.Wait || x.Next == 0 || x.Ends == 0 {
		t.Errorf("%+v", x)
	}
	d.m.Press(4)
	soon(t, "the hand", func() bool { return s.State().DeskPilot.Held })
	d.look(1500 * time.Millisecond)
	if !slices.Equal(d.inputs, []int{4}) || len(d.scenes) < 2 {
		t.Error("a hand on the mixer is only for the mixer:", d.inputs, len(d.scenes))
	}
	soon(t, "it goes on by itself", func() bool { st := s.State(); in, _ := d.m.Now(); return !st.DeskPilot.Held && in != 4 })
	if err := s.Go("wait", true); err != nil {
		t.Fatal(err)
	}
	d.look(2500 * time.Millisecond)
	if st := s.State(); !st.Pilot.Held || st.DeskPilot.Held || len(d.inputs) < 2 || len(d.scenes) != 1 {
		t.Error("a hand on the scenes is only for the scenes:", d.inputs, len(d.scenes))
	}
	// Unplugged and back.
	d.m.Mute(true)
	soon(t, "it does not answer", func() bool { return s.State().DeskPilot.Wait })
	d.m.Mute(false)
	soon(t, "it is back", func() bool { return !s.State().DeskPilot.Wait })
	d.look(4 * time.Second)
	if len(d.inputs) < 3 {
		t.Error("it did not go on after being unplugged:", d.inputs)
	}
	if err := s.DeskPilot(DeskOff); err != nil || s.State().DeskPilot != nil {
		t.Fatal("off:", err)
	}
	d.look(1500 * time.Millisecond)
	if len(d.inputs) != 1 {
		t.Error("it goes on after it was stopped:", d.inputs)
	}
}

// One list with scenes and cameras of the mixer: a camera is never seen before it is the one.
func TestScenesAndMixerInOneList(t *testing.T) {
	d := withDesk(t)
	s := d.s
	d.set(func(a *Auto) {
		a.Mixer = Cameras{Steps: []Entry{{Input: 1, Seconds: 1}, {Input: 2, Seconds: 1}}}
		a.Both = Cameras{Cut: true, Steps: []Entry{{Take: d.a, Seconds: 1}, {Input: 2, Seconds: 1}, {Input: 3, Seconds: 1}, {Take: d.b, Seconds: 1}, {Input: 4, Seconds: 1}}}
	})
	if err := s.DeskPilot(DeskOn); err != nil {
		t.Fatal(err)
	}
	if err := s.Pilot(PilotBoth); err != nil {
		t.Fatal(err)
	}
	if s.State().DeskPilot != nil {
		t.Error("two hands on the mixer")
	}
	soon(t, "the first one", func() bool { return s.State().Program == d.a })
	d.look(12 * time.Second)
	want := []string{"a", "2", "3", "b", "4"}
	if len(d.pairs) < 9 {
		t.Error("too few changes:", d.pairs)
	}
	for i, x := range d.pairs {
		if x != want[i%5] {
			t.Fatal("what was seen:", d.pairs)
		}
	}
	// Somebody presses a camera while the scene of the mixer is on air: it waits.
	soon(t, "the camera 3", func() bool { in, _ := d.m.Now(); return s.State().Program == d.desk && in == 3 })
	time.Sleep(300 * time.Millisecond)
	d.m.Press(1)
	soon(t, "the hand", func() bool { return s.State().Pilot.Held })
	d.look(2500 * time.Millisecond)
	if !slices.Equal(d.pairs, []string{"1"}) {
		t.Error("it did not leave the control:", d.pairs)
	}
	d.set(func(a *Auto) { a.Both.BackSec = 1 })
	d.look(4 * time.Second)
	if len(d.pairs) < 3 {
		t.Error("it did not go on by itself:", d.pairs)
	}
	// The pilot of the mixer takes it back.
	if err := s.DeskPilot(DeskOn); err != nil {
		t.Fatal(err)
	}
	if st := s.State(); st.Pilot != nil || st.DeskPilot == nil {
		t.Error("two hands on the mixer")
	}
}

// Who speaks is seen, be it in a camera of the mixer or in a scene; and when the same one speaks for long, everyone.
func TestVoicesInTheMixer(t *testing.T) {
	d := withDesk(t)
	s := d.s
	s.mu.Lock()
	s.set.Mics = []Mic{{ID: "ana", Name: "Ana"}, {ID: "beto", Name: "Beto"}}
	s.mu.Unlock()
	speak := func(sec float64, ana, beto float32) {
		for range int(sec * 10) {
			s.mu.Lock()
			s.hear(map[string]float32{"ana": ana, "beto": beto}, time.Now())
			s.mu.Unlock()
			time.Sleep(100 * time.Millisecond)
		}
	}
	d.set(func(a *Auto) {
		a.Mixer = Cameras{Way: WayVoice, Cut: true, LeastSec: 1, WideInput: 4, RestSec: 5, Voices: []Voice{{Mic: "ana", Input: 1}, {Mic: "beto", Input: 2}}}
		a.Both = Cameras{Way: WayVoice, Cut: true, LeastSec: 1, WideInput: 4, Voices: []Voice{{Mic: "ana", Input: 3}, {Mic: "beto", Take: d.b}}}
	})
	if err := s.DeskPilot(DeskOn); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		ana, beto float32
		want      int
	}{{-20, -50, 1}, {-50, -20, 2}, {-20, -20, 4}, {-20, -50, 1}} {
		speak(3, c.ana, c.beto)
		if in, _ := d.m.Now(); in != c.want {
			t.Errorf("%v: camera %d", c, in)
		}
	}
	wide := false
	for range 6 {
		speak(1, -20, -50)
		in, _ := d.m.Now()
		wide = wide || in == 4
	}
	if !wide {
		t.Error("the same one speaks for long, and everyone is never seen")
	}
	if err := s.Pilot(PilotBoth); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		ana, beto float32
		scene     string
		in        int
	}{{-50, -20, d.b, 0}, {-20, -50, d.desk, 3}, {-20, -20, d.desk, 4}, {-50, -20, d.b, 0}} {
		speak(3, c.ana, c.beto)
		if in, _ := d.m.Now(); s.State().Program != c.scene || c.in != 0 && in != c.in {
			t.Errorf("%v: camera %d in %s", c, in, s.State().Program)
		}
	}
}

// Somebody touches the mixer in the very moment in which it was going to change: whoever touches it always has the control.
func TestAHandInTheMomentOfTheChange(t *testing.T) {
	d := withDesk(t)
	s := d.s
	d.set(func(a *Auto) {
		a.Mixer = Cameras{Cut: true, Steps: []Entry{{Input: 1, Seconds: 1}, {Input: 2, Seconds: 1}, {Input: 3, Seconds: 1}}}
	})
	if err := s.DeskPilot(DeskOn); err != nil {
		t.Fatal(err)
	}
	for i := range 12 {
		soon(t, "it goes by itself", func() bool { x := s.State().DeskPilot; return !x.Held && x.Ends != 0 })
		early := time.Duration(i-6) * 20 * time.Millisecond // from a little before the change to a little after
		ends := time.UnixMilli(s.State().DeskPilot.Ends)
		time.Sleep(time.Until(ends) + early)
		d.m.Press(4)
		soon(t, "the hand", func() bool { return s.State().DeskPilot.Held })
		if err := s.DeskPilot(DeskGo); err != nil {
			t.Fatal(err)
		}
	}
}
