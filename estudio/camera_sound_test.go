//go:build windows

package estudio

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nodo/estudio/mixer"
	"nodo/estudio/mixer/sim"
	"nodo/estudio/motor"
)

func TestTheSoundOfACamera(t *testing.T) {
	all := []motor.Device{{ID: "bmd", Name: "Micrófono (Blackmagic Design)"}, {ID: "elg", Name: "Interfaz de sonido digital (2- Elgato HD60 X)"},
		{ID: "a", Name: "Micrófono (USB Video)"}, {ID: "b", Name: "Micrófono (2- USB Video)"}, {ID: "plain", Name: "Cam Link"}, {ID: "x", Name: "Micrófono (Blackmagic Design Studio)"}}
	for name, want := range map[string]string{"Blackmagic Design": "bmd", "Elgato HD60 X": "elg", "USB Video": "", "cam link": "plain", "OBS Virtual Camera": "", "": "", "Black": ""} {
		if got := soundOfCamera(name, all); got != want {
			t.Errorf("%q: %q, not %q", name, got, want)
		}
	}
}

// The studio opens the sounds of the mixer, and says before the air when all of them are closed.
func TestTheSoundOfTheMixerFromTheStudio(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	m, err := sim.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	a, err := s.AddTake(Take{Name: "ATEM", Kind: KindCamera, Device: "none:none", Audio: "none:sound", Sound: true, Mixer: &Mixer{By: ByNet, Address: m.Addr()}})
	if err != nil || a.Audio != "none:sound" {
		t.Fatalf("%v %+v", err, a)
	}
	soon(t, "the sounds of the mixer", func() bool { return len(s.State().Mixer.Sounds) == 6 })
	warned := func() bool {
		s.Check()
		for _, c := range s.State().Review.Checks {
			if c.ID == "mixer" {
				return c.State == CheckWarn && len(c.About) == 1 && c.About[0] == a.ID
			}
		}
		return false
	}
	if !warned() {
		t.Error("the mixer is silent and nobody says it")
	}
	if err := s.MixSound(1301, mixer.SoundFollow, nil); err != ErrInvalid {
		t.Errorf("a microphone follows no camera: %v", err)
	}
	if err := s.MixSound(9, mixer.SoundOn, nil); err != ErrNotFound {
		t.Errorf("there is no such input: %v", err)
	}
	low := -9.0
	if err := s.MixSound(2, mixer.SoundFollow, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.MixSound(2, "", &low); err != nil {
		t.Fatal(err)
	}
	soon(t, "the sound of a camera", func() bool { x := s.State().Mixer.Sounds[1]; return x.How == mixer.SoundFollow && x.Volume == -9 })
	soon(t, "the end of the review", func() bool { return !s.State().Review.Running })
	if warned() {
		t.Error("it is heard and it says it is not")
	}
	time.Sleep(50 * time.Millisecond)
	a.Audio, a.Sound = "", false // only the picture
	if err := s.ChangeTake(a); err != nil || s.State().Takes[0].Audio != "" {
		t.Errorf("%v %+v", err, s.State().Takes[0])
	}
}

// A picture of this computer goes to the mixer, is chosen and goes over its cameras. What cannot be done says why.
func TestThePicturesOfTheMixerFromTheStudio(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	if err := s.MixStill(mixer.Over, 0, true); err != ErrDesk {
		t.Errorf("with no mixer: %v", err)
	}
	m, err := sim.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if _, err := s.AddTake(Take{Name: "ATEM", Kind: KindCamera, Device: "none:none", Mixer: &Mixer{By: ByNet, Address: m.Addr()}}); err != nil {
		t.Fatal(err)
	}
	st := func() mixer.Stills { return s.State().Mixer.Stills }
	soon(t, "its store", func() bool { return st().Room == sim.Room })
	file := filepath.Join(t.TempDir(), "logo.png")
	p := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	for i := range p.Pix {
		p.Pix[i] = 255
	}
	var b bytes.Buffer
	_ = png.Encode(&b, p)
	if err := os.WriteFile(file, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"logo.png", filepath.Dir(file), os.Args[0], file + "x"} {
		if err := s.LoadStill(bad, "x", mixer.WhereFull, 0); err != ErrFile {
			t.Errorf("%s: %v", bad, err)
		}
	}
	phone, name := &Server{s: s, phone: true}, "Logo"
	if _, err := phone.do(deed{Do: "mixStill", Text: "load", Files: []string{file}, Name: &name}); err == nil {
		t.Error("the phone opens files of this computer")
	}
	if _, err := (&Server{s: s}).do(deed{Do: "mixStill", Text: "load", Files: []string{file}, Name: &name, Kind: mixer.WhereTopRight, N: 20}); err != nil {
		t.Fatal(err)
	}
	soon(t, "the picture", func() bool {
		x := st()
		return len(x.Kept) == 1 && x.Kept[0].Name == name && x.Sending == -1 && x.Chosen == 0
	})
	if err := s.MixStill(mixer.Choose, 7, false); err != ErrNotFound {
		t.Errorf("there is none there: %v", err)
	}
	if _, err := phone.do(deed{Do: "mixStill", Text: "over", On: true}); err != nil {
		t.Errorf("the phone: %v", err)
	}
	soon(t, "over the cameras", func() bool { return st().Over })
	if err := s.MixStill(mixer.Drop, 0, false); err != ErrOnAir {
		t.Errorf("it is seen: %v", err)
	}
	time.Sleep(300 * time.Millisecond) // it is still coming in
	if err := s.MixStill(mixer.Over, 0, false); err != nil {
		t.Fatal(err)
	}
	soon(t, "it leaves", func() bool { return !st().Over })
	if err := s.MixStill(mixer.Drop, 0, false); err != nil {
		t.Fatal(err)
	}
	soon(t, "an empty store", func() bool { return len(st().Kept) == 0 })
}
