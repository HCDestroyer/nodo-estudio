//go:build windows

package motor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func spent() time.Duration {
	var a, b, k, u windows.Filetime
	_ = windows.GetProcessTimes(windows.CurrentProcess(), &a, &b, &k, &u)
	return time.Duration(k.Nanoseconds()+u.Nanoseconds()-2*(&windows.Filetime{}).Nanoseconds()) * time.Nanosecond
}

// TestReplayCost measures keeping several cameras in memory: NODO_MEDIR is pictures per second, height, cameras and encoder.
func TestReplayCost(t *testing.T) {
	if os.Getenv("NODO_MEDIR") == "" {
		t.Skip("only to measure")
	}
	var fps, height, views int
	var enc string
	if _, err := fmt.Sscanf(strings.ReplaceAll(os.Getenv("NODO_MEDIR"), ",", " "), "%d %d %d %s", &fps, &height, &views, &enc); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	e, err := Open(Config{Root: os.Getenv("NODO_MOTOR"), Config: dir, Video: Video{1920, 1080, fps}})
	if err != nil {
		t.Fatal(err)
	}
	run(t, e, dir, fps, height, views, enc)
	e.Close()
}

func run(t *testing.T, e *Engine, dir string, fps, height, views int, enc string) {
	var cams []Source
	var vs []*View
	var es []Encoder
	var rs []*Replay
	e.Do(func() {
		for i := range max(1, views) {
			s := NewSource("ffmpeg_source", fmt.Sprint("cam", i), Settings{"is_local_file": true, "local_file": filepath.ToSlash(filepath.Join(os.Getenv("NODO_CLIPS"), fmt.Sprintf("cam%d.mp4", i%4+1))), "looping": true, "hw_decode": true})
			s.Keep(true)
			s.Active(true)
			cams = append(cams, s)
		}
		SetChannel(0, cams[0])
	})
	time.Sleep(3 * time.Second)
	if views > 0 {
		e.Do(func() {
			for i := range views {
				v := e.NewView(cams[i], height)
				set := Settings{"bitrate": 12000, "rate_control": "CBR", "keyint_sec": 1, "bf": 0}
				if enc == "obs_x264" {
					set["preset"], set["bitrate"] = "ultrafast", 8000
				}
				x := NewVideoEncoder(enc, fmt.Sprint("replay", i), set)
				v.Encodes(x)
				a := NewAudioEncoder(fmt.Sprint("sound", i), 128)
				r := NewReplay(fmt.Sprint("r", i), filepath.ToSlash(dir), 8, 200)
				if !r.Start(x, a) {
					t.Errorf("replay %d does not start: %s", i, r.Error())
				}
				vs, es, rs = append(vs, v), append(es, x, a), append(rs, r)
			}
		})
	}
	time.Sleep(2 * time.Second)
	c0, h0, t0 := spent(), e.Health(), time.Now()
	time.Sleep(9 * time.Second)
	c1, h1 := spent(), e.Health()
	t.Logf("%d fps, %d views of %d with %s: %.0f %% of a core, %d of %d late, %+v", fps, views, height, enc, 100*(c1-c0).Seconds()/time.Since(t0).Seconds(), h1.Lagged-h0.Lagged, h1.Frames-h0.Frames, h1)
	if len(rs) > 0 {
		b := time.Now()
		rs[0].Save()
		for rs[0].Saved() == "" && time.Since(b) < 5*time.Second {
			time.Sleep(5 * time.Millisecond)
		}
		f := rs[0].Saved()
		o, _ := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_name,avg_frame_rate,nb_frames:format=duration,size", "-of", "compact", f).CombinedOutput()
		t.Logf("saved in %.2f s: %s\n%s", time.Since(b).Seconds(), filepath.Base(f), o)
	}
	e.Do(func() {
		for _, r := range rs {
			r.Stop()
		}
	})
	time.Sleep(time.Second)
	e.Do(func() {
		for _, r := range rs {
			r.Release()
		}
		for _, x := range es {
			x.Release()
		}
		for _, v := range vs {
			v.Close()
		}
		SetChannel(0, 0)
		for _, s := range cams {
			s.Release()
		}
	})
}
