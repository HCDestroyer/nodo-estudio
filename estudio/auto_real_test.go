//go:build windows

package estudio

import (
	"fmt"
	"image/color"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"nodo/estudio/mixer"
)

// The cameras change by themselves among everything there may be on a table: a real ATEM, that is changing its own
// cameras meanwhile, network cameras, a video and a picture. One network camera goes away and comes back.
// CAMARAS are the addresses of real network cameras, separated by spaces.
func TestRealMixerWithEverythingElse(t *testing.T) {
	name := os.Getenv("ATEM_CAMARA")
	if name == "" {
		t.Skip("no mixer")
	}
	s := engine(t, defaults())
	defer s.Close()
	device := ""
	for _, d := range s.Devices().Cameras {
		if strings.Contains(d.Name, name) {
			device = d.ID
		}
	}
	add := func(k Take) string {
		t.Helper()
		k, err := s.AddTake(k)
		if err != nil {
			t.Fatal(err)
		}
		return k.ID
	}
	g, err := s.AddGraphic(Graphic{Name: "barras", Kind: GraphicTicker, Title: "PRUEBA", Style: "franja", Color: "#ffffff", Motion: "none"})
	if err != nil {
		t.Fatal(err)
	}
	from := freeUDP(t)
	sender := send(t, "-f", "rtp_mpegts", fmt.Sprintf("rtp://127.0.0.1:%d", from))
	atem := add(Take{Name: "ATEM", Kind: KindCamera, Device: device, Mixer: &Mixer{By: ByUSB, Names: map[int]MixerName{atemBars: {Cues: Cues{Live: []string{g.ID}}}}}})
	guard := add(Take{Name: "portón", Kind: KindStream, URL: camera(t, from)})
	film := add(Take{Name: "video", Kind: KindVideo, File: clip("tono.mp4"), Loop: true})
	paper := add(Take{Name: "imagen", Kind: KindImage, File: paint(t, color.RGBA{255, 0, 0, 255})})
	order := []string{"ATEM", "portón", "video", "imagen"}
	steps := []Entry{{Take: atem, Seconds: 2}, {Take: guard, Seconds: 2}, {Take: film, Seconds: 2}, {Take: paper, Seconds: 2}}
	all := []string{atem, guard, film, paper}
	for i, u := range strings.Fields(os.Getenv("CAMARAS")) {
		id := add(Take{Name: fmt.Sprint("real ", i+1), Kind: KindStream, URL: u})
		order, steps, all = append(order, fmt.Sprint("real ", i+1)), append(steps, Entry{Take: id, Seconds: 2}), append(all, id)
	}
	soon(t, "the mixer", func() bool { return s.State().Mixer.On })
	was := s.State().Mixer.State
	defer func() {
		_ = s.Mix("program", was.Program)
		_ = s.Mix("preview", was.Preview)
		soon(t, "the mixer as it was", func() bool { m := s.State().Mixer; return m.Program == was.Program && m.Preview == was.Preview })
	}()
	_ = s.Mix("program", atemBlack)
	_ = s.Mix("preview", atemBars)
	until(t, "every picture", 15*time.Second, func() bool {
		has := s.State().Has
		return !slices.ContainsFunc(all, func(id string) bool { return !has[id] })
	})
	a := s.State().Auto
	a.Cameras = Cameras{Cut: true, Steps: steps}
	if err := s.SetAuto(a); err != nil {
		t.Fatal(err)
	}
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	if err := s.Pilot(PilotCameras); err != nil {
		t.Fatal(err)
	}
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() { // somebody works the mixer meanwhile
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			case <-time.After(700 * time.Millisecond):
				_ = s.Mix(mixer.Cut, 0)
			}
		}
	}()
	defer func() { close(stop); <-stopped }()

	check := func(want []string, rounds int) {
		t.Helper()
		names, at := s.follow_(len(want)*rounds+2, time.Duration(len(want)*rounds)*2*time.Second+6*time.Second)
		t.Log(names, at)
		if len(names) < len(want)*rounds {
			t.Errorf("only %v", names)
			return
		}
		for i := 1; i < len(names)-1; i++ {
			was, is := slices.Index(want, names[i]), slices.Index(want, names[i+1])
			if was < 0 || is != (was+1)%len(want) {
				t.Errorf("after %s goes %s", names[i], names[i+1])
			}
			if d := at[i+1] - at[i]; d < 1700*time.Millisecond || d > 2500*time.Millisecond {
				t.Errorf("%s lasted %v", names[i], d)
			}
		}
	}
	check(order, 2)
	_ = sender.Process.Kill()
	until(t, "the camera that went away is seen", 9*time.Second, func() bool { return !s.State().Has[guard] })
	s.follow_(2, 5*time.Second)
	check(slices.DeleteFunc(slices.Clone(order), func(n string) bool { return n == "portón" }), 1)
	send(t, "-f", "rtp_mpegts", fmt.Sprintf("rtp://127.0.0.1:%d", from))
	until(t, "the camera is back", 14*time.Second, func() bool { return s.State().Has[guard] })
	s.follow_(5, 12*time.Second)
	check(order, 1)

	long := time.Since(began).Seconds()
	late := s.State().Late
	file := s.StopRecording()
	defer os.Remove(file)
	pictures := len(tiny(t, file))
	t.Logf("%d pictures in %.1f s, late %+v", pictures, long, late)
	if pictures < int(long*30*0.97) {
		t.Error("pictures are missing in the recording")
	}
}
