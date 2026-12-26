//go:build windows

package estudio

import (
	"image/color"
	"os/exec"
	"testing"
	"time"
)

// TestNoEmptyPicture looks at each picture of a recording: nothing black may slip in between a video and what comes next.
func TestNoEmptyPicture(t *testing.T) {
	red, green := video(t, "rojo", "red", 1.6), video(t, "verde", "0x00ff00", 1.3)
	set := defaults()
	set.Output.Folder = t.TempDir()
	s := engine(t, set)
	defer s.Close()
	k, err := s.AddTake(Take{Name: "amarilla", Kind: KindImage, File: paint(t, color.RGBA{255, 255, 0, 255})})
	if err != nil {
		t.Fatal(err)
	}
	clip, err := s.AddTake(Take{Name: "video", Kind: KindVideo, File: red, Loop: true})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "yellow", 4*time.Second, func() bool { return s.State().Has[k.ID] })
	_ = s.Go(k.ID, true)
	time.Sleep(700 * time.Millisecond)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(700 * time.Millisecond)
	for _, cut := range []bool{true, false, true} { // a video by hand, that starts from its beginning
		_ = s.Go(clip.ID, cut)
		time.Sleep(2200 * time.Millisecond) // it begins again too
		_ = s.Go(k.ID, true)
		time.Sleep(500 * time.Millisecond)
	}
	a := s.State().Auto
	a.Channel = Channel{Exact: true, Lists: []List{{ID: "a", Name: "a", Items: []Entry{{File: red}, {File: green}, {Take: k.ID, Seconds: 1}}}}}
	if err := s.SetAuto(a); err != nil {
		t.Fatal(err)
	}
	if err := s.Pilot(PilotChannel); err != nil {
		t.Fatal(err)
	}
	time.Sleep(9 * time.Second)
	_ = s.Pilot("")
	file := s.State().Recording.File
	s.StopRecording()
	until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
	b, err := exec.Command("ffmpeg", "-v", "error", "-i", file, "-vf", "scale=1:1:flags=area,format=rgb24", "-f", "rawvideo", "-").Output()
	if err != nil || len(b) < 300*3 {
		t.Fatal(err, len(b))
	}
	for i := 0; i+2 < len(b); i += 3 {
		if max(b[i], b[i+1], b[i+2]) < 110 {
			t.Errorf("picture %d (%.2f s) is empty: %v", i/3, float64(i/3)/30, b[i:i+3])
		}
	}
}
