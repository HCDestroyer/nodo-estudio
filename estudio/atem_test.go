//go:build windows

package estudio

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"nodo/estudio/mixer"
)

// What the mixer makes by itself, so nobody's cameras are looked at.
const (
	atemBlack = 0
	atemBars  = 1000
)

// tiny is every picture of a file, very small, in RGB.
const tinyW, tinyH = 64, 36

func tiny(t *testing.T, file string) [][]byte {
	t.Helper()
	b, err := exec.Command("ffmpeg", "-v", "error", "-i", file, "-an", "-vf", "scale=64:36:flags=area", "-pix_fmt", "rgb24", "-f", "rawvideo", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	var out [][]byte
	for n := tinyW * tinyH * 3; len(b) >= n; b = b[n:] {
		out = append(out, b[:n])
	}
	return out
}

// light is how much light a piece of a small picture has, 0 to 255.
func light(p []byte, x0, y0, x1, y1 int) int {
	sum := 0
	for y := y0; y < y1; y++ {
		for _, v := range p[(y*tinyW+x0)*3 : (y*tinyW+x1)*3] {
			sum += int(v)
		}
	}
	return sum / ((y1 - y0) * (x1 - x0) * 3)
}

// What each camera of a real ATEM gives, measured and never looked at: its light, its detail and how much it moves.
func TestRealMixerSignals(t *testing.T) {
	name := os.Getenv("ATEM_CAMARA")
	if name == "" {
		t.Skip("no mixer")
	}
	s := engine(t, defaults())
	defer s.Close()
	var camera, sound string
	for _, d := range s.Devices().Cameras {
		if strings.Contains(d.Name, name) {
			camera = d.ID
		}
	}
	for _, d := range s.Devices().Mics {
		if strings.Contains(d.Name, name) {
			sound = d.ID
		}
	}
	a, err := s.AddTake(Take{Name: "ATEM", Kind: KindCamera, Device: camera, Mixer: &Mixer{By: ByUSB}})
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.AddMic(Mic{Name: "ATEM", Device: sound, Volume: 100})
	if err != nil {
		t.Fatal(err)
	}
	soon(t, "the mixer and its picture", func() bool { st := s.State(); return st.Mixer.On && st.Has[a.ID] })
	was := s.State().Mixer.State
	defer func() {
		_ = s.Mix("program", was.Program)
		_ = s.Mix("preview", was.Preview)
		soon(t, "the mixer as it was", func() bool { m := s.State().Mixer; return m.Program == was.Program && m.Preview == was.Preview })
	}()
	if err := s.Go(a.ID, true); err != nil {
		t.Fatal(err)
	}
	for _, in := range was.Inputs {
		if !in.Camera {
			continue
		}
		if err := s.Mix("program", in.ID); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Second)
		if err := s.StartRecording(); err != nil {
			t.Fatal(err)
		}
		loud := float32(-200)
		for range 30 {
			loud = max(loud, s.Levels()[m.ID])
			time.Sleep(100 * time.Millisecond)
		}
		file := s.StopRecording()
		all := tiny(t, file)
		os.Remove(file)
		least, most, moves := 255, 0, 0
		for i, p := range all {
			for j, v := range p {
				least, most = min(least, int(v)), max(most, int(v))
				if i > 0 {
					moves += max(int(v), int(all[i-1][j])) - min(int(v), int(all[i-1][j]))
				}
			}
		}
		t.Logf("%s: light %d, from %d to %d, moves %.3f, sound %.1f dB", in.Name, light(all[len(all)/2], 0, 0, tinyW, tinyH), least, most, float64(moves)/float64(len(all)*len(all[0])), loud)
	}
}

// A real ATEM plugged to this computer: ATEM_CAMARA="part of the name of its camera" go test -run RealMixer. With
// ATEM_RED=address it is controlled by the network. Look first that it is not on air nor recording: its cameras are changed,
// and at the end they are left as they were.
func TestRealMixer(t *testing.T) {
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
	if device == "" {
		t.Fatalf("not in the list of cameras: %+v", s.Devices().Cameras)
	}
	g, err := s.AddGraphic(Graphic{Name: "barras", Kind: GraphicTicker, Title: "PRUEBA", Style: "franja", Color: "#ffffff", Motion: "none"})
	if err != nil {
		t.Fatal(err)
	}
	how := Mixer{By: ByUSB, Names: map[int]MixerName{atemBars: {Cues: Cues{Live: []string{g.ID}}}}}
	if to := os.Getenv("ATEM_RED"); to != "" {
		how.By, how.Address = ByNet, to
	}
	began := time.Now()
	a, err := s.AddTake(Take{Name: "ATEM", Kind: KindCamera, Device: device, Mixer: &how})
	if err != nil {
		t.Fatal(err)
	}
	soon(t, "the mixer", func() bool { return s.State().Mixer.On })
	t.Logf("control in %v", time.Since(began).Round(time.Millisecond))
	was := s.State().Mixer.State
	t.Logf("%s, program %d, preview %d, %d inputs", was.Model, was.Program, was.Preview, len(was.Inputs))
	defer func() {
		_ = s.Mix("program", was.Program)
		_ = s.Mix("preview", was.Preview)
		soon(t, "the mixer as it was", func() bool { m := s.State().Mixer; return m.Program == was.Program && m.Preview == was.Preview })
	}()
	soon(t, "its picture", func() bool { return s.State().Has[a.ID] })
	t.Logf("picture in %v", time.Since(began).Round(time.Millisecond))
	if err := s.Go(a.ID, true); err != nil {
		t.Fatal(err)
	}
	soon(t, "the graphics", func() bool { st := s.State(); return !st.Warming && s.isDrawn() })

	do := func(what string, input int, right func(m *MixerState) bool) {
		t.Helper()
		at := time.Now()
		if err := s.Mix(what, input); err != nil {
			t.Fatal(err)
		}
		for !right(s.State().Mixer) {
			if time.Since(at) > 3*time.Second {
				t.Errorf("%s %d: it stays in %+v", what, input, s.State().Mixer.State)
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
		t.Logf("%-8s %4d in %v", what, input, time.Since(at).Round(time.Millisecond))
	}
	onAir := func(program, preview int) func(*MixerState) bool {
		return func(m *MixerState) bool { return !m.Moving && m.Program == program && m.Preview == preview }
	}
	for _, in := range was.Inputs { // every camera goes on air and to the next
		if in.Camera {
			do("program", in.ID, func(m *MixerState) bool { return m.Program == in.ID })
			do("preview", in.ID, func(m *MixerState) bool { return m.Preview == in.ID })
		}
	}
	do("program", atemBlack, func(m *MixerState) bool { return m.Program == atemBlack })
	do("preview", atemBars, onAir(atemBlack, atemBars))
	do("cut", 0, onAir(atemBars, atemBlack))
	do("take", atemBlack, onAir(atemBlack, atemBars))
	do("auto", 0, func(m *MixerState) bool { return m.Moving })
	soon(t, "the end of the transition", func() bool { return onAir(atemBars, atemBlack)(s.State().Mixer) })
	do("cut", 0, onAir(atemBlack, atemBars))

	time.Sleep(time.Second)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	cuts := 16
	if long, _ := time.ParseDuration(os.Getenv("LARGO")); long > 0 {
		cuts = int(long / (1210 * time.Millisecond))
	}
	for range cuts {
		if err := s.Mix(mixer.Cut, 0); err != nil {
			t.Error(err)
		}
		time.Sleep(1210 * time.Millisecond)
	}
	late := s.State().Late
	file := s.StopRecording()
	defer os.Remove(file)
	// In what is recorded: when its picture changes and when the graphic of the bars comes and goes, at the top over their
	// black part.
	var picture, graphic []int
	var litP, litG bool
	for i, p := range tiny(t, file) {
		if on := light(p, 0, 10, 40, 30) > 60; on != litP {
			litP, picture = on, append(picture, i)
		}
		if on := light(p, 57, 0, 64, 1) > 15; on != litG {
			litG, graphic = on, append(graphic, i)
		}
	}
	if cuts == 16 {
		t.Logf("the picture changes at %v", picture)
		t.Logf("the graphic at         %v", graphic)
	}
	if len(picture) != cuts || len(graphic) != cuts {
		t.Errorf("%d cuts: the picture changes %d times and the graphic %d", cuts, len(picture), len(graphic))
	} else {
		early, far := map[int]int{}, 0
		for i := range picture {
			n := picture[i] - graphic[i]
			early[n]++
			far = max(far, n, -n)
		}
		t.Logf("how many pictures the graphic comes before its camera, and how many times: %v", early)
		if far > 3 { // the control and the picture come by different ways: up to 0.1 s nobody sees it
			t.Error("the graphic does not go with its camera")
		}
	}
	t.Logf("%d cuts, late pictures: %.2f%%", cuts, late)
	t.Log(probe(t, file))
	if out := os.Getenv("NODO_OUT"); out != "" && len(picture) > 1 {
		frame(t, file, seconds(time.Duration((picture[0]+picture[1])/2)*time.Second/30), "atem-barras")
	}
}

// The sound of a real mixer comes by its cable: the studio finds which one it is, and says how loud it is also when the mixer
// sends silence.
func TestRealCameraSound(t *testing.T) {
	name := os.Getenv("ATEM_CAMARA")
	if name == "" {
		t.Skip("no mixer")
	}
	s := engine(t, defaults())
	defer s.Close()
	var c Camera
	for _, d := range s.Devices().Cameras {
		if strings.Contains(d.Name, name) {
			c = d
		}
	}
	if c.Sound == "" || c.Mic == "" {
		t.Fatalf("its sound was not found: %+v of %+v", c, s.Devices().Sounds)
	}
	a, err := s.AddTake(Take{Name: "ATEM", Kind: KindCamera, Device: c.ID, Volume: 100, Mixer: &Mixer{By: ByUSB}})
	if err != nil {
		t.Fatal(err)
	}
	soon(t, "the mixer and its picture", func() bool { st := s.State(); return st.Has[a.ID] && len(st.Mixer.Sounds) > 0 })
	was := s.State().Mixer.Sounds
	defer func() { // as they were
		for _, x := range was {
			_ = s.MixSound(x.Input, x.How, nil)
			time.Sleep(50 * time.Millisecond)
		}
		soon(t, "the sounds as they were", func() bool { return slices.Equal(s.State().Mixer.Sounds, was) })
	}()
	for _, x := range was { // with all of them closed there is nothing at all, and nothing to measure
		if err := s.MixSound(x.Input, mixer.SoundOn, nil); err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := s.Go(a.ID, true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	t.Logf("only the picture: %v dB", s.Levels()[a.ID])
	a.Sound = true
	began := time.Now()
	if err := s.ChangeTake(a); err != nil {
		t.Fatal(err)
	}
	if got := s.State().Takes[0].Audio; got != c.Sound {
		t.Errorf("it opens %q, not %q", got, c.Sound)
	}
	defer func() {
		if t.Failed() {
			o := s.open[a.ID]
			t.Logf("levels %v, picture %v, the mixer %+v, it came %d times", s.Levels(), s.State().Has[a.ID], s.State().Mixer.Sounds, o.meter.Came())
		}
	}()
	soon(t, "its sound", func() bool { l, ok := s.Levels()[a.ID]; return ok && l > -100 && l < 0 })
	t.Logf("with its sound: %v dB in %v", s.Levels()[a.ID], time.Since(began).Round(time.Millisecond))
	soon(t, "its picture again", func() bool { return s.State().Has[a.ID] })
	a.Sound = false // it is heard with any scene from now on
	if err := s.ChangeTake(a); err != nil {
		t.Fatal(err)
	}
	m, err := s.AddMic(Mic{Name: "ATEM", Device: c.Mic, Volume: 100})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second) // it may be pure silence, -100: what matters is that it opens, and that the engine closes after
	s.mu.Lock()
	came := s.mics[m.ID].meter.Came()
	s.mu.Unlock()
	t.Logf("apart: %v dB, it came %d times", s.Levels()[m.ID], came)
	if came < 10 {
		t.Error("the microphone gives nothing")
	}
}
