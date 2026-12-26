//go:build windows

package estudio

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"testing"
	"time"

	"nodo/estudio/motor"
)

// What is heard in the headphones never changes the program: a muted sound that is listened to is not recorded, not even a
// moment of it when it is let go. The tone is almost silent, because it plays in this computer.
func TestEars(t *testing.T) {
	set := defaults()
	set.Output.Height = 720
	set.Takes = append([]Take{{ID: "a", Name: "a", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true, Volume: 25}}, set.Takes...)
	s := engine(t, set)
	defer s.Close()
	if err := s.Listen("a", true); err != ErrEars {
		t.Errorf("listening without headphones: %v", err)
	}
	var ears motor.Device
	def := motor.DefaultSpeaker()
	for _, d := range s.Devices().Speakers {
		if d.ID != "default" && (ears.ID == "" || d.ID != def) { // better one that nobody is using
			ears = d
		}
	}
	if ears.ID == "" {
		t.Skip("this computer has nowhere to play")
	}
	t.Logf("default found: %v, another one used: %v", def != "", ears.ID != def)
	var src motor.Source
	var m *motor.Meter
	s.e.Do(func() {
		src = motor.NewSource("wasapi_output_capture", "loop", motor.Settings{"device_id": ears.ID})
		m = s.e.NewMeter(src)
	})
	defer s.e.Do(func() { m.Close(); src.Release() })
	plays := func(what string, want bool) {
		t.Helper()
		var v float32
		for end := time.Now().Add(4 * time.Second); time.Now().Before(end); { // Windows keeps up to a second of what it plays
			m.Peak()
			time.Sleep(500 * time.Millisecond)
			if v = m.Peak(); (v > -75) == want {
				return
			}
		}
		t.Errorf("%s: %.1f dB in the headphones, wanted to hear it: %v", what, v, want)
	}
	until(t, "the tone", 5*time.Second, func() bool { return s.Levels()["a"] > -75 })
	plays("nothing asked", false)
	if err := s.SetEars(Ears{Device: ears.ID, Name: ears.Name}); err != nil {
		t.Fatal(err)
	}
	plays("only chosen", false)
	if err := s.Listen("a", true); err != nil {
		t.Fatal(err)
	}
	plays("before it is on air", true)
	change := func(muted bool) {
		t.Helper()
		x := *s.set.take("a")
		x.Muted = muted
		if err := s.ChangeTake(x); err != nil {
			t.Fatal(err)
		}
	}
	change(true)
	if !s.State().Takes[0].Listen {
		t.Error("changing the take forgot that it is listened to")
	}
	if err := s.Go("a", true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	plays("muted and on air", true)
	for _, wait := range []int{450, 900, 1100, 1400} { // let go and taken again
		if err := s.Listen("a", false); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Duration(wait) * time.Millisecond)
		if err := s.Listen("a", true); err != nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	if err := s.Listen("a", false); err != nil {
		t.Fatal(err)
	}
	plays("let go", false)
	t.Logf("muted until %.1f s", time.Since(s.rec.since).Seconds())
	time.Sleep(2 * time.Second)
	quiet := time.Since(s.rec.since).Seconds() - 1.6 // the file does not begin exactly with the order
	change(false)
	time.Sleep(time.Second)
	if err := s.SetEars(Ears{Device: ears.ID, Name: ears.Name, Program: true}); err != nil {
		t.Fatal(err)
	}
	plays("all that goes out", true)
	time.Sleep(time.Second)
	heardAt := time.Since(s.rec.since).Seconds() - 0.8
	if _, err := s.AddMic(Mic{Name: "Esta computadora", Device: ears.ID, System: true}); err != nil {
		t.Fatal(err)
	}
	if !s.State().EarsHeld {
		t.Error("the headphones are taken by the program too, and it does not say so")
	}
	plays("held", false)
	if err := s.RemoveMic(s.State().Mics[0].ID); err != nil {
		t.Fatal(err)
	}
	plays("free again", true)
	if err := s.Go("wait", true); err != nil {
		t.Fatal(err)
	}
	plays("out of the air", false)
	file := s.StopRecording()
	for at := 0.0; at < quiet; at += 0.25 {
		if v := peakOf(t, file, at, 0.25); v > -85 {
			t.Errorf("the muted sound was recorded at %.2f s: %.1f dB", at, v)
		}
	}
	if v := peakOf(t, file, heardAt, 0.6); v < -80 {
		t.Errorf("the sound was not recorded: %.1f dB", v)
	}
	if err := s.SetEars(Ears{}); err != nil || s.State().Ears.Device != "" || s.State().Takes[0].Listen {
		t.Error(fmt.Sprint("it still listens ", err))
	}
}

// peakOf is the loudest moment of a recording between two moments, in dB.
func peakOf(t *testing.T, file string, from, long float64) float64 {
	t.Helper()
	b, err := exec.Command("ffmpeg", "-hide_banner", "-ss", fmt.Sprint(from), "-t", fmt.Sprint(long), "-i", file, "-vn", "-af", "volumedetect", "-f", "null", "-").CombinedOutput()
	m := regexp.MustCompile(`max_volume: (-?[\d.]+|-inf) dB`).FindSubmatch(b)
	if err != nil || m == nil {
		t.Fatalf("%v: %s", err, b)
	}
	v, err := strconv.ParseFloat(string(m[1]), 64)
	if err != nil {
		return -120
	}
	return v
}
