//go:build windows

package motor

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The engine test needs the library: NODO_MOTOR is the folder with bin/64bit, obs-plugins and data, and the test must be
// built into its bin/64bit (scripts/probar.sh does it). NODO_CLIPS has cam1.mp4 to cam4.mp4 and tono.mp4.
func TestEngine(t *testing.T) {
	root, clips := os.Getenv("NODO_MOTOR"), os.Getenv("NODO_CLIPS")
	if root == "" || clips == "" {
		t.Skip("NODO_MOTOR and NODO_CLIPS are not set")
	}
	out := os.Getenv("NODO_OUT")
	if out == "" {
		out = t.TempDir()
	}
	log, _ := os.Create(filepath.Join(out, "motor.log"))
	defer log.Close()
	v := Video{1920, 1080, 30}
	began := time.Now()
	e, err := Open(Config{Root: root, Config: filepath.Join(out, "config"), Video: v, Log: func(s string) { log.WriteString(s + "\n") }})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("libobs %s in %v, failed modules %v", e.Version(), time.Since(began).Round(time.Millisecond), e.Failed)
	t.Logf("encoders: %s", strings.Join(e.Encoders(), " "))
	full := Rect{0, 0, 1920, 1080}
	var srcs []Source
	var scenes []Scene
	var fade Transition
	var meter *Meter
	var rec *Output
	var venc, aenc Encoder
	file := filepath.Join(out, "programa.mp4")
	os.Remove(file)
	e.Do(func() {
		for _, c := range []string{"tono", "cam2", "cam3", "cam4"} {
			s := NewSource("ffmpeg_source", c, Settings{"local_file": filepath.ToSlash(filepath.Join(clips, c+".mp4")), "looping": true, "hw_decode": true, "restart_on_activate": false})
			s.Keep(true)
			srcs = append(srcs, s)
			sc := NewScene(c)
			sc.Add(s, full, false)
			scenes = append(scenes, sc)
		}
		two := NewScene("dos")
		two.Add(srcs[1], Rect{0, 0, 960, 1080}, true)
		two.Add(srcs[2], Rect{960, 0, 960, 1080}, true)
		scenes = append(scenes, two)
		fade = NewFade(v)
		SetChannel(0, fade.Source)
		fade.Cut(scenes[0].Source())
		meter = e.NewMeter(srcs[0])
		t.Logf("cameras %d, microphones %d, windows %d", len(Devices("dshow_input", "video_device_id")), len(Devices("wasapi_input_capture", "device_id")), len(Devices("window_capture", "window")))
		venc = NewVideoEncoder("obs_nvenc_h264_tex", "video", Settings{"bitrate": 6000, "rate_control": "CBR", "keyint_sec": 2})
		aenc = NewAudioEncoder("audio", 160)
		rec = NewOutput("mp4_output", "rec", Settings{"path": filepath.ToSlash(file)}, "", "")
	})
	var sheets atomic.Int32
	var last atomic.Pointer[image.RGBA]
	e.Do(func() {
		var cells []Source
		for _, s := range scenes {
			cells = append(cells, s.Source())
		}
		e.SetCells(cells)
		e.Sheet(5, func(m *image.RGBA) { sheets.Add(1); last.Store(m) })
	})
	time.Sleep(1500 * time.Millisecond)
	meter.Peak()
	e.Do(func() {
		if !rec.Start(venc, aenc) {
			t.Errorf("recording did not start: %s", rec.Error())
		}
	})
	before := e.Health()
	for i := range 4 {
		time.Sleep(1500 * time.Millisecond)
		e.Do(func() {
			if i%2 == 0 {
				fade.Fade(scenes[i+1].Source(), 500)
			} else {
				fade.Cut(scenes[(i+1)%5].Source())
			}
		})
	}
	peak := meter.Peak()
	after := e.Health()
	t.Logf("tone %.1f dB, %d sheets, frames %d, late %d, %.2f ms a frame, dropped %d", peak, sheets.Load(), after.Frames-before.Frames, after.Lagged-before.Lagged, after.FrameMs, rec.Dropped())
	if peak < -40 || peak > 0.5 {
		t.Errorf("the tone measures %.1f dB", peak)
	}
	if sheets.Load() < 20 {
		t.Errorf("only %d sheets", sheets.Load())
	}
	if m := last.Load(); m != nil {
		f, _ := os.Create(filepath.Join(out, "hoja.png"))
		png.Encode(f, m)
		f.Close()
	}
	e.Do(func() { rec.Stop() })
	for i := 0; i < 50 && rec.Active(); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	e.Do(func() {
		rec.Release()
		venc.Release()
		aenc.Release()
		meter.Close()
		e.SetCells(nil)
		SetChannel(0, 0)
		fade.Release()
		for _, s := range scenes {
			s.Release()
		}
		for _, s := range srcs {
			s.Keep(false)
			s.Release()
		}
	})
	e.Close()
	st, err := os.Stat(file)
	if err != nil || st.Size() < 1_000_000 {
		t.Fatalf("the recording is not there: %v", err)
	}
}
