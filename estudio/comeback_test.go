//go:build windows

package estudio

import (
	"image/color"
	"path/filepath"
	"testing"
	"time"
)

func TestComesBackAfterACut(t *testing.T) {
	set := defaults()
	set.Output.Folder = t.TempDir()
	s := engine(t, set)
	defer func() { s.Close() }()
	if WasLive(s.opt.Settings) {
		t.Error("it says it was live before anything")
	}
	img, err := s.AddTake(Take{Name: "roja", Kind: KindImage, File: paint(t, color.RGBA{255, 0, 0, 255})})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Go(img.ID, true)
	o := s.State().Output
	o.Address, o.Folder, o.RecordOnAir = "udp://127.0.0.1:19931", set.Output.Folder, true
	if err := s.SetOutput(o); err != nil {
		t.Fatal(err)
	}
	if err := s.StartAir(); err != nil {
		t.Fatal(err)
	}
	if !WasLive(s.opt.Settings) {
		t.Fatal("the file does not say it is on air")
	}
	cut, err := Load(s.opt.Settings) // what a fall would leave
	if err != nil || !cut.Doing.Air || !cut.Doing.Record || cut.Program != img.ID {
		t.Fatalf("%v %+v", err, cut.Doing)
	}

	// Ended by the person: nothing to go on with.
	s.StopAir()
	s.StopRecording()
	if WasLive(s.opt.Settings) {
		t.Error("ended, it still says it is live")
	}

	// The next start finds the cut, says it, and goes on only when told.
	s.mu.Lock()
	s.cut, s.set.Doing = cut.Doing, cut.Doing
	s.keep()
	s.mu.Unlock()
	time.Sleep(600 * time.Millisecond)
	if st := s.State(); !st.Cut || st.Air != nil || st.Recording != nil {
		t.Errorf("cut %v, air %v", st.Cut, st.Air)
	}
	if err := s.ComeBack(); err != nil {
		t.Fatal(err)
	}
	st := s.State()
	if st.Cut || st.Air == nil || st.Recording == nil || st.Program != img.ID || st.Notice != "back" {
		t.Errorf("it did not go on: %+v", st)
	}
	if s.ComeBack() != nil || s.State().Air == nil {
		t.Error("twice")
	}
	s.StopAir()
	s.StopRecording()

	// Someone who does not want it.
	s.mu.Lock()
	s.cut = cut.Doing
	s.mu.Unlock()
	s.LeaveCut()
	if s.State().Cut || WasLive(s.opt.Settings) {
		t.Error("it insists")
	}
	if m, _ := filepath.Glob(filepath.Join(set.Output.Folder, "*.mp4")); len(m) != 2 {
		t.Errorf("%d recordings", len(m))
	}
	if a := s.Beats(); a == 0 {
		t.Error("no beats")
	}
}
