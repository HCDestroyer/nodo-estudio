//go:build windows

package estudio

import (
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"nodo/estudio/motor"
)

// loudness is the mean and the highest level of a piece of a file, in dB.
func loudness(t *testing.T, file string, from, long time.Duration) (mean, peak float64) {
	t.Helper()
	out, err := exec.Command("ffmpeg", "-hide_banner", "-ss", strconv.FormatFloat(from.Seconds(), 'f', 2, 64), "-t", strconv.FormatFloat(long.Seconds(), 'f', 2, 64),
		"-i", file, "-vn", "-af", "volumedetect", "-f", "null", "-").CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
	read := func(name string) float64 {
		m := regexp.MustCompile(name + `: (-?[0-9.]+|-inf) dB`).FindSubmatch(out)
		if m == nil || string(m[1]) == "-inf" {
			return math.Inf(-1)
		}
		v, _ := strconv.ParseFloat(string(m[1]), 64)
		return v
	}
	return read("mean_volume"), read("max_volume")
}

// A real console or microphone, plugged to this computer: CONSOLA="part of its name" LARGO=20s go test -run RealConsole.
// Only levels are looked at, and the recording is deleted.
func TestRealConsole(t *testing.T) {
	name := os.Getenv("CONSOLA")
	if name == "" {
		t.Skip("no console")
	}
	long, _ := time.ParseDuration(os.Getenv("LARGO"))
	long = max(long, 20*time.Second)
	same, _ := strconv.Atoi(os.Getenv("SEGUIDO")) // always open at this volume, to look only for cuts
	set := defaults()
	set.Output.Height = 720
	set.Takes = append([]Take{{ID: "a", Name: "a", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true, Volume: 25}}, set.Takes...)
	s := engine(t, set)
	defer s.Close()
	var in, out motor.Device
	for _, d := range s.Devices().Mics {
		if strings.Contains(d.Name, name) {
			in = d
		}
	}
	for _, d := range s.Devices().Speakers {
		if strings.Contains(d.Name, name) {
			out = d
		}
	}
	if in.ID == "" {
		t.Fatalf("not in the list of sounds: %+v", s.Devices().Mics)
	}
	t.Logf("in %q, out %q", in.Name, out.Name)
	m, err := s.AddMic(Mic{Name: "Consola", Device: in.ID, Volume: 100})
	if err != nil {
		t.Fatal(err)
	}
	low, high := float32(0), float32(-200)
	time.Sleep(2 * time.Second)
	for range 30 {
		v := s.Levels()[m.ID]
		low, high = min(low, v), max(high, v)
		time.Sleep(100 * time.Millisecond)
	}
	t.Logf("level of the console: %.1f to %.1f dB", low, high)
	if high < -95 {
		t.Errorf("the console gives no sound at all")
	}
	if out.ID != "" { // the tone, very low, in what the console plays; never the console in itself
		var src motor.Source
		var meter *motor.Meter
		s.e.Do(func() {
			src = motor.NewSource("wasapi_output_capture", "loop", motor.Settings{"device_id": out.ID})
			meter = s.e.NewMeter(src)
		})
		if err := s.SetEars(Ears{Device: out.ID, Name: out.Name}); err != nil {
			t.Error(err)
		}
		if err := s.Listen("a", true); err != nil {
			t.Error(err)
		}
		until(t, "the tone in the headphones of the console", 6*time.Second, func() bool { return meter.Peak() > -75 })
		if err := s.Listen("a", false); err != nil {
			t.Error(err)
		}
		s.e.Do(func() { meter.Close(); src.Release() })
	}
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	part := long / 4
	step := func(muted bool, volume int) (from time.Duration) {
		if same > 0 {
			muted, volume = false, same
		}
		m.Muted, m.Volume = muted, volume
		if err := s.ChangeMic(m); err != nil {
			t.Fatal(err)
		}
		from = time.Since(began) + time.Second
		time.Sleep(part)
		return from
	}
	open, muted, half, again := step(false, 100), step(true, 100), step(false, 50), step(false, 100)
	st := s.State()
	file := s.StopRecording()
	defer os.Remove(file)
	piece := part - 2*time.Second
	for _, x := range []struct {
		what string
		from time.Duration
	}{{"open", open}, {"muted", muted}, {"half", half}, {"open again", again}} {
		mean, peak := loudness(t, file, x.from, piece)
		t.Logf("%-10s mean %.1f dB, highest %.1f dB", x.what, mean, peak)
		if x.what == "muted" && same == 0 && peak > -80 {
			t.Error("muted and it is recorded")
		}
		if x.what != "muted" && math.IsInf(mean, -1) {
			t.Errorf("%s: silence", x.what)
		}
	}
	// A console always has some noise: exact silence is sound that was lost.
	gaps, _ := exec.Command("ffmpeg", "-hide_banner", "-i", file, "-vn", "-af", "silencedetect=noise=-100dB:d=0.01", "-f", "null", "-").CombinedOutput()
	for _, g := range regexp.MustCompile(`silence_end: [0-9.]+ \| silence_duration: [0-9.]+`).FindAll(gaps, -1) {
		t.Logf("%s", g)
	}
	t.Logf("late pictures: %.2f%%, muted from %v for %v", st.Late, muted-time.Second, part)
	t.Log(probe(t, file))
}
