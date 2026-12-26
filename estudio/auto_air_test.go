//go:build windows

package estudio

import (
	"fmt"
	"image/color"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// video of one colour, with a tone.
func video(t *testing.T, name, colour string, seconds float64) string {
	p := filepath.Join(t.TempDir(), name+".mp4")
	if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", fmt.Sprintf("color=%s:size=640x360:rate=30:duration=%v", colour, seconds), "-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=440:duration=%v", seconds), "-pix_fmt", "yuv420p", "-c:a", "aac", p).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	return p
}

// follow writes down what goes on air, with its time, until it has seen so many changes.
func (s *Studio) follow_(n int, most time.Duration) (names []string, at []time.Duration) {
	began := time.Now()
	for last := ""; len(names) < n && time.Since(began) < most; time.Sleep(20 * time.Millisecond) {
		st := s.State()
		name := st.Program
		if t := st.take(name); t != nil {
			name = t.Name
		} else if st.Pilot != nil {
			name = st.Pilot.Name
		}
		if name != last {
			last = name
			names, at = append(names, name), append(at, time.Since(began).Round(100*time.Millisecond))
		}
	}
	return names, at
}

func TestCamerasChangeByThemselves(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	var ids []string
	for i, c := range []color.Color{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{0, 0, 255, 255}} {
		k, err := s.AddTake(Take{Name: fmt.Sprint("c", i+1), Kind: KindImage, File: paint(t, c)})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, k.ID)
	}
	dead, err := s.AddTake(Take{Name: "sin señal", Kind: KindStream, URL: "srt://127.0.0.1:1"})
	if err != nil {
		t.Fatal(err)
	}
	if s.Pilot(PilotCameras) != ErrEmpty || s.Pilot("x") == nil || s.PlayAds(true) != ErrEmpty {
		t.Error("it began with nothing to do")
	}
	until(t, "pictures", 5*time.Second, func() bool { return s.State().Has[ids[2]] })
	a := s.State().Auto
	a.Cameras = Cameras{Cut: true, Steps: []Entry{{Take: ids[0], Seconds: 1}, {Take: dead.ID, Seconds: 5}, {Take: ids[1], Seconds: 2}, {Take: ids[2], Seconds: 1}}}
	if err := s.SetAuto(a); err != nil {
		t.Fatal(err)
	}
	if err := s.Pilot(PilotCameras); err != nil {
		t.Fatal(err)
	}
	names, at := s.follow_(6, 9*time.Second)
	t.Log(names, at)
	if g := fmt.Sprint(names); g != "[Espera c1 c2 c3 c1 c2]" && g != "[c1 c2 c3 c1 c2 c3]" {
		t.Error("the order")
	}
	if d := at[3] - at[2]; names[2] == "c2" && (d < 1800*time.Millisecond || d > 2400*time.Millisecond) {
		t.Errorf("c2 lasted %v", d)
	}
	// Someone takes the control: it waits until it is told to go on.
	_ = s.Go(ids[2], true)
	_ = s.Go(ids[0], true)
	time.Sleep(3 * time.Second)
	if st := s.State(); st.Program != ids[0] || st.Pilot == nil || !st.Pilot.Held {
		t.Errorf("it went on alone: %+v", st.Pilot)
	}
	s.PilotOn()
	until(t, "it goes on", 4*time.Second, func() bool { return s.State().Program == ids[1] })
	_ = s.Pilot("")
	on := s.State().Program
	time.Sleep(2500 * time.Millisecond)
	if s.State().Program != on || s.State().Pilot != nil {
		t.Error("it does not stop")
	}
}

func TestChannel(t *testing.T) {
	red, green, ad := video(t, "rojo", "red", 3), video(t, "verde", "0x00ff00", 2), video(t, "anuncio", "blue", 1.5)
	set := defaults()
	s := engine(t, set)
	defer s.Close()
	k, err := s.AddTake(Take{Name: "estudio", Kind: KindImage, File: paint(t, color.RGBA{255, 255, 0, 255})})
	if err != nil {
		t.Fatal(err)
	}
	a := s.State().Auto
	a.Channel = Channel{Exact: true, Lists: []List{{ID: "dia", Name: "Día", Items: []Entry{{File: red}, {File: `C:\no\existe.mp4`}, {File: green}, {Take: k.ID, Seconds: 1}}}, {ID: "noche", Name: "Noche", Items: []Entry{{File: green}}}}}
	a.Ads = Ads{Items: []Entry{{File: ad}}, Count: 1}
	if err := s.SetAuto(a); err != nil {
		t.Fatal(err)
	}
	if err := s.Pilot(PilotChannel); err != nil {
		t.Fatal(err)
	}
	names, at := s.follow_(6, 14*time.Second)
	t.Log(names, at, s.State().Pilot.Skipped)
	want := []string{"Espera", "rojo", "verde", "estudio", "rojo", "verde"}
	if len(names) < 6 {
		t.Fatal(names)
	}
	if fmt.Sprint(names) != fmt.Sprint(want) && fmt.Sprint(names[:5]) != fmt.Sprint(want[1:]) {
		t.Errorf("the order: %v", names)
	}
	for i, long := range map[string]time.Duration{"rojo": 3 * time.Second, "verde": 2 * time.Second} {
		for n := range len(names) - 1 {
			if d := at[n+1] - at[n]; names[n] == i && (d < long-300*time.Millisecond || d > long+500*time.Millisecond) {
				t.Errorf("%s lasted %v", i, d)
			}
		}
	}
	if s.State().Pilot.Skipped != "existe" {
		t.Error("the file that is not there is not told")
	}

	// A pause by hand in the middle of a video, that goes on where it was.
	until(t, "red again", 6*time.Second, func() bool { p := s.State().Pilot; return p.Name == "rojo" })
	time.Sleep(time.Second)
	if err := s.PlayAds(true); err != nil {
		t.Fatal(err)
	}
	names, at = s.follow_(4, 9*time.Second)
	t.Log(names, at)
	if len(names) > 0 && names[0] == "rojo" {
		names, at = names[1:], at[1:]
	}
	if len(names) < 3 || names[0] != "anuncio" || names[1] != "rojo" || names[2] != "verde" {
		t.Errorf("the pause: %v", names)
	} else if d := at[2] - at[1]; d < 1400*time.Millisecond || d > 2500*time.Millisecond {
		t.Errorf("after the pause red lasted %v of the 2 s that were left", d)
	}

	// A block that begins now does not wait.
	n := time.Now()
	s.mu.Lock()
	s.set.Auto.Channel.Blocks = []Block{{Days: []int{0, 1, 2, 3, 4, 5, 6}, At: n.Format("15:04"), List: "noche"}}
	s.mu.Unlock()
	until(t, "the new list", 3*time.Second, func() bool { p := s.State().Pilot; return p.List == "Noche" && p.Name == "verde" })
	// One alone goes round and round.
	first := s.State().Program
	until(t, "it begins again", 4*time.Second, func() bool { return s.State().Program != first })

	// The person goes to the studio and comes back to the channel.
	_ = s.Go(k.ID, true)
	time.Sleep(2500 * time.Millisecond)
	if st := s.State(); st.Program != k.ID || !st.Pilot.Held {
		t.Errorf("%+v", st.Pilot)
	}
	// From there, a pause goes back to the studio.
	if err := s.PlayAds(true); err != nil {
		t.Fatal(err)
	}
	until(t, "the pause", 3*time.Second, func() bool { p := s.State().Pilot; return p != nil && p.Ads })
	until(t, "the studio again", 4*time.Second, func() bool { return s.State().Program == k.ID })
	_ = s.Pilot("")
	if s.State().Program != k.ID {
		t.Error("stopping took the person's take away")
	}

	// A pause without any automation, cut short.
	_ = s.PlayAds(true)
	until(t, "the pause", 3*time.Second, func() bool { p := s.State().Pilot; return p != nil && p.Ads })
	_ = s.PlayAds(false)
	if st := s.State(); st.Program != k.ID || st.Pilot != nil {
		t.Errorf("after the pause: %v %+v", st.Program, st.Pilot)
	}
	time.Sleep(2 * time.Second)
	s.mu.Lock()
	for id := range s.open {
		if s.set.take(id) == nil {
			t.Errorf("%s was left open", id)
		}
	}
	s.mu.Unlock()
}
