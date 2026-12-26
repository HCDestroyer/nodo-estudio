//go:build windows

package estudio

import (
	"image"
	"testing"
	"time"

	"nodo/estudio/mixer/sim"
)

// written is how much of the bottom left of a picture is nearly white.
func written(m image.Image) (n int) {
	b := m.Bounds()
	for y := b.Dy() * 2 / 3; y < b.Dy(); y++ {
		for x := range b.Dx() / 2 {
			if r, g, b, _ := m.At(x, y).RGBA(); min(r, g, b) > 0xd000 {
				n++
			}
		}
	}
	return n
}

// The name over the picture is that of the camera the mixer has on air, in what is recorded.
func TestTheNameOverThePictureFollowsTheMixer(t *testing.T) {
	s := engine(t, defaults())
	m, err := sim.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	a, err := s.AddTake(Take{Name: "ATEM", Kind: KindCamera, Device: "none:none", Mixer: &Mixer{By: ByNet, Address: m.Addr(), Names: map[int]MixerName{1: {Title: "Lucía Marroquín de León"}, 2: {Title: "Ana"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Go(a.ID, true); err != nil {
		t.Fatal(err)
	}
	for _, g := range s.State().Graphics {
		if g.Follow {
			_ = s.ShowGraphic(g.ID, true)
		}
	}
	soon(t, "the mixer and the graphics", func() bool { st := s.State(); return st.Mixer.On && !st.Warming && s.isDrawn() })
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	if err := s.Mix("program", 2); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	file := s.StopRecording()
	long, short := written(frame(t, file, seconds(2*time.Second), "atem-1")), written(frame(t, file, seconds(5*time.Second), "atem-2"))
	t.Logf("wide name %d, narrow name %d", long, short)
	if short < 50 || long < 2*short {
		t.Errorf("the name does not follow: %d and %d", long, short)
	}
}
