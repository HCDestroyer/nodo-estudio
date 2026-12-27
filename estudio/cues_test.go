package estudio

import (
	"slices"
	"testing"
	"time"

	"nodo/estudio/mixer/sim"
)

func TestCued(t *testing.T) {
	s := Settings{Program: "mix", Preview: "b", Takes: []Take{
		{ID: "a", Kind: KindCamera, Cues: Cues{Live: []string{"a-live"}, Next: []string{"a-next"}}, Mixer: &Mixer{Names: map[int]MixerName{
			1: {Cues: Cues{Live: []string{"one"}, Next: []string{"one-next"}}}, 2: {Cues: Cues{Live: []string{"two"}, Next: []string{"two-next"}}}}}},
		{ID: "b", Kind: KindCamera, Cues: Cues{Live: []string{"b-live"}, Next: []string{"b-next"}}},
		{ID: "mix", Kind: KindMix, Parts: []string{"a", "b"}, Places: []Place{{Size: 100}, {Size: 100, Hidden: true}}, Cues: Cues{Live: []string{"mix-live"}}},
	}}
	for _, x := range []struct {
		name             string
		program, preview string
		known            bool
		want             []string
	}{
		{"seen inside of another", "mix", "b", true, []string{"a-live", "b-next", "mix-live", "one", "two-next"}},
		{"the mixer is not there", "a", "a", false, []string{"a-live", "one"}},
		{"the mixer comes next", "b", "a", true, []string{"a-next", "b-live", "one-next"}},
		{"a file of the channel", "roll-1", "a", true, []string{"a-next", "one-next"}},
	} {
		s.Program, s.Preview = x.program, x.preview
		var got []string
		for id := range s.cued(chosen{input: 1}, 2, x.known) {
			got = append(got, id)
		}
		slices.Sort(got)
		if !slices.Equal(got, x.want) {
			t.Errorf("%s: %v", x.name, got)
		}
	}
}

func TestFollowTheCamera(t *testing.T) {
	lit := map[string]bool{"clock": true, "by hand": true}
	var f follow
	go_ := func(ids ...string) (on, off []string) {
		want := map[string]bool{}
		for _, id := range ids {
			want[id] = true
		}
		on, off = f.step(want, func(id string) bool { return lit[id] })
		for _, id := range on {
			lit[id] = true
		}
		for _, id := range off {
			lit[id] = false
		}
		return on, off
	}
	go_()
	if on, off := go_("one", "both", "by hand"); !slices.Equal(on, []string{"both", "one"}) || len(off) > 0 {
		t.Errorf("the first camera: %v %v", on, off)
	}
	if on, off := go_("two", "both"); !slices.Equal(on, []string{"two"}) || !slices.Equal(off, []string{"one"}) {
		t.Errorf("the second: %v %v", on, off)
	}
	lit["two"] = false // somebody took it out
	if on, off := go_("two", "both"); len(on)+len(off) > 0 {
		t.Errorf("it was turned off by hand: %v %v", on, off)
	}
	go_()
	if on, _ := go_("two"); !slices.Equal(on, []string{"two"}) {
		t.Errorf("its camera comes again: %v", on)
	}
	if !lit["by hand"] || !lit["clock"] {
		t.Error("what somebody had put is gone")
	}
	f = follow{} // it opens again with the camera on air
	if on, off := go_("two"); len(on)+len(off) > 0 {
		t.Errorf("it opened: %v %v", on, off)
	}
	if _, off := go_(); !slices.Equal(off, []string{"two"}) {
		t.Errorf("after opening: %v", off)
	}
}

// Each camera of the mixer brings its graphics, at once.
func TestGraphicsFollowTheMixer(t *testing.T) {
	s := engine(t, defaults())
	defer func() { s.Close() }()
	m, err := sim.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	var ids []string
	for _, name := range []string{"uno", "dos", "sigue", "escena"} {
		g, err := s.AddGraphic(Graphic{Name: name, Kind: GraphicTicker, Title: name, Style: "franja"})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, g.ID)
	}
	a, err := s.AddTake(Take{Name: "ATEM", Kind: KindCamera, Device: "none:none", Mixer: &Mixer{By: ByNet, Address: m.Addr(), Names: map[int]MixerName{
		1: {Cues: Cues{Live: ids[:1]}}, 2: {Cues: Cues{Live: ids[1:2], Next: ids[2:3]}}}}})
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.AddTake(Take{Name: "otra", Kind: KindCamera, Device: "none:other", Cues: Cues{Live: ids[3:]}})
	if err != nil {
		t.Fatal(err)
	}
	lit := func() (out string) {
		for _, g := range s.State().Graphics {
			if g.On && slices.Contains(ids, g.ID) {
				out += g.Name + " "
			}
		}
		return out
	}
	if err := s.Go(a.ID, true); err != nil {
		t.Fatal(err)
	}
	soon(t, "the mixer", func() bool { return s.State().Mixer.On })
	_ = s.Mix("program", 1)
	_ = s.Mix("preview", 3)
	soon(t, "the first camera", func() bool { return lit() == "uno " })
	for _, x := range []struct {
		do, want string
		input    int
	}{{"preview", "uno sigue ", 2}, {"cut", "dos ", 0}, {"program", "uno ", 1}, {"program", "", 3}, {"program", "dos ", 2}} {
		if err := s.Mix(x.do, x.input); err != nil {
			t.Fatal(err)
		}
		began := time.Now()
		for lit() != x.want && time.Since(began) < 2*time.Second {
			time.Sleep(5 * time.Millisecond)
		}
		if took := time.Since(began); lit() != x.want {
			t.Errorf("%s %d: %q, not %q", x.do, x.input, lit(), x.want)
		} else {
			t.Logf("%s %d in %v", x.do, x.input, took.Round(time.Millisecond))
		}
	}
	if err := s.Go(other.ID, true); err != nil || lit() != "sigue escena " { // the mixer is prepared, with its camera 2
		t.Errorf("another scene: %v %q", err, lit())
	}
}
