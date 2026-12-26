//go:build windows

package estudio

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"nodo/estudio/motor"
)

func TestCheckReplay(t *testing.T) {
	r := Replay{On: true, Seconds: 500, Last: 1, Speed: 5, Sources: []string{"program", "a", "a", "gone"}}
	r.check(func(id string) bool { return id == "a" })
	if r.Seconds != 60 || r.Last != 3 || r.Speed != 20 || len(r.Sources) != 2 || r.memory() != 2*60*12*11/80 {
		t.Errorf("%+v %d", r, r.memory())
	}
	s := defaults()
	s.Replay = Replay{}
	s.repair()
	if s.Replay.Seconds != 20 || s.Replay.On || !s.Replay.Tag {
		t.Errorf("old settings: %+v", s.Replay)
	}
}

// colours makes a video that changes its colour every second.
func colours(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "colores.mp4")
	args, all := []string{"-v", "error", "-y"}, ""
	for i, c := range []string{"red", "lime", "blue", "yellow", "magenta", "cyan"} {
		args = append(args, "-f", "lavfi", "-i", "color="+c+":s=1280x720:r=30:d=1")
		all += fmt.Sprintf("[%d:v]", i)
	}
	args = append(args, "-filter_complex", all+"concat=n=6", "-pix_fmt", "yuv420p", "-preset", "ultrafast", "-g", "30", file)
	if o, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, o)
	}
	return file
}

// seen reads the colours of a recording, one letter per picture: k is black.
func seen(t *testing.T, file string) string {
	t.Helper()
	b, err := exec.Command("ffmpeg", "-v", "error", "-i", file, "-vf", "crop=iw/2:ih/2:iw/4:ih/3,scale=1:1:flags=area", "-pix_fmt", "rgb24", "-f", "rawvideo", "-").Output()
	if err != nil || len(b) == 0 {
		t.Fatalf("%v", err)
	}
	var out bytes.Buffer
	for i := 0; i+2 < len(b); i += 3 {
		n := 0
		for k := range 3 {
			if b[i+k] > 120 {
				n |= 1 << k
			}
		}
		out.WriteByte("krgybmcw"[n])
	}
	return out.String()
}

func TestSeenAgain(t *testing.T) {
	set := defaults()
	set.Output.Folder, set.FadeMs = t.TempDir(), 200
	s := engine(t, set)
	defer s.Close()
	cam, err := s.AddTake(Take{Name: "cámara", Kind: KindVideo, File: colours(t), Loop: true})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Go(cam.ID, true)
	if s.Again(cam.ID, 4, 50) == nil {
		t.Error("there is nothing to see again yet")
	}
	many := []string{}
	for range 5 {
		many = append(many, ReplayProgram)
	}
	if s.SetReplay(Replay{On: true, Seconds: 10, Last: 4, Speed: 50, Tag: true, Sources: append(many, cam.ID, "nothing")}) != nil {
		t.Fatal("it does not begin")
	}
	until(t, "six seconds in memory", 12*time.Second, func() bool { h := s.State().Again.Held; return h[cam.ID] >= 6 && h[ReplayProgram] >= 6 })
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	asked := time.Now()
	if err := s.Again(cam.ID, 4, 50); err != nil {
		t.Fatal(err)
	}
	if s.Again(cam.ID, 4, 50) != ErrBusy {
		t.Error("twice at once")
	}
	until(t, "on air", 4*time.Second, func() bool { p := s.State().Again.Playing; return p != nil && p.Ends > 0 })
	t.Logf("on air in %.2f s", time.Since(asked).Seconds())
	if x := s.drawing(time.Now(), false).Graphics; len(x) == 0 || x[len(x)-1].ID != "replay" {
		t.Error("the word is not over it")
	}
	began := time.Now()
	until(t, "the camera again", 12*time.Second, func() bool { st := s.State(); return st.Again.Playing == nil && st.Program == cam.ID })
	long := time.Since(began).Seconds()
	time.Sleep(700 * time.Millisecond)

	// One of the clips, at its speed, cut by the person.
	clips := s.State().Again.Clips
	if len(clips) != 1 {
		t.Fatalf("%+v", clips)
	}
	if err := s.PlayClip(clips[0].ID, 3, 100); err != nil {
		t.Fatal(err)
	}
	until(t, "the clip", 3*time.Second, func() bool { p := s.State().Again.Playing; return p != nil && p.Ends > 0 })
	time.Sleep(500 * time.Millisecond)
	s.StopReplay()
	if s.State().Program != cam.ID {
		t.Error("it does not go back")
	}
	file := s.StopRecording()
	c := seen(t, file)
	t.Logf("%.1f s, pictures %s", long, c)
	if long < 6.5 || long > 9.2 {
		t.Errorf("four seconds at half speed took %.1f", long)
	}
	for i := range len(c) {
		if c[i] == 'k' {
			t.Errorf("black in picture %d", i)
			break
		}
	}
	slow := 0
	for i, n := 1, 1; i < len(c); i++ {
		if n++; c[i] != c[i-1] {
			if n > 52 {
				slow++
			}
			n = 0
		}
	}
	if slow < 2 {
		t.Errorf("only %d colours last two seconds", slow)
	}

	kept, err := s.KeepClip(clips[0].ID)
	if err != nil || !s.State().Again.Clips[0].Kept {
		t.Fatal(err)
	}
	if n := len(seen(t, kept)); n < 6*30 {
		t.Errorf("the clip has %d pictures", n)
	}

	// Without its take there is nothing in memory, and at the end no file is left.
	_ = s.Go("wait", true)
	if err := s.RemoveTake(cam.ID); err != nil {
		t.Fatal(err)
	}
	if st := s.State(); len(st.Replay.Sources) != 1 || st.Again.Held[cam.ID] != 0 {
		t.Errorf("%+v %+v", st.Replay, st.Again)
	}
	_ = s.SetReplay(Replay{})
	until(t, "nothing in memory", 4*time.Second, func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return len(s.replays.rings)+len(s.replays.closing) == 0
	})
}

// The graphics card compresses only so many pictures at once: what is recorded and what goes out come first.
func TestReplaysMakeRoom(t *testing.T) {
	set := defaults()
	set.Output.Folder = t.TempDir()
	s := engine(t, set)
	defer s.Close()
	if s.encoder == "obs_x264" {
		t.Skip("this computer has no card that compresses")
	}
	if err := s.SetReplay(Replay{On: true, Seconds: 10, Sources: []string{ReplayProgram}}); err != nil {
		t.Fatal(err)
	}
	var outs []*motor.Replay
	var encs []motor.Encoder
	s.e.Do(func() {
		for i := range 20 {
			v, a := motor.NewVideoEncoder(s.encoder, fmt.Sprint("fill", i), motor.Settings{"bitrate": 1000}), motor.NewAudioEncoder(fmt.Sprint("fill sound", i), 64)
			o := motor.NewReplay(fmt.Sprint("fill", i), filepath.ToSlash(os.TempDir()), 5, 5)
			encs = append(encs, v, a)
			outs = append(outs, o)
			if !o.Start(v, a) {
				break
			}
		}
	})
	t.Logf("%d more fit", len(outs)-1)
	if len(outs) == 20 {
		t.Skip("this card has no end")
	}
	if err := s.StartRecording(); err != nil {
		t.Errorf("the recording does not begin: %v", err)
	}
	time.Sleep(1500 * time.Millisecond)
	st := s.State()
	if st.Recording == nil || len(st.Again.Held) != 0 || len(st.Again.Failed) != 1 {
		t.Errorf("%+v %+v", st.Recording, st.Again)
	}
	if n := len(seen(t, s.StopRecording())); n < 30 {
		t.Errorf("%d pictures", n)
	}
	s.e.Do(func() {
		for _, o := range outs {
			o.Stop()
		}
	})
	time.Sleep(time.Second)
	s.e.Do(func() {
		for _, o := range outs {
			o.Release()
		}
		for _, e := range encs {
			e.Release()
		}
	})
}
