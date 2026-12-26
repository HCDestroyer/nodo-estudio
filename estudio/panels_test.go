//go:build windows

package estudio

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPanels(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	picture := paint(t, color.RGBA{255, 0, 0, 255})
	img, err := s.AddTake(Take{Name: "roja", Kind: KindImage, File: picture, Group: " Fotos "})
	if err != nil || img.Group != "Fotos" {
		t.Fatal(err, img.Group)
	}
	phone, err := s.AddTake(Take{Name: "teléfono", Kind: KindPhone})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddTake(Take{Name: "las dos", Kind: KindMix, Layout: "side", Parts: []string{img.ID, phone.ID}}); err != nil {
		t.Fatal(err)
	}
	files, err := s.AddMedia([]string{picture})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddGraphic(Graphic{Name: "logo", Kind: GraphicLogo, Items: files, Size: 20}); err != nil {
		t.Fatal(err)
	}
	logo := filepath.Join(s.graphicsDir(), files[0].File)
	fade := 900
	name := "Noticias"
	s.Over(&fade, &name)
	_ = s.Go(img.ID, true)
	first := s.State().Panel

	if err := s.NewPanel("  ", false, nil); err == nil {
		t.Error("a panel without a name")
	}
	if err := s.NewPanel("Deportes", false, nil); err != nil {
		t.Fatal(err)
	}
	st := s.State()
	if st.Name != "Deportes" || len(st.Takes) != 1 || st.Program != "wait" || len(st.Graphics) != 2 || len(st.Panels) != 2 || !st.Panels[0].Open || st.Panels[1].Name != "Noticias" || st.Panels[1].Takes != 3 || st.FadeMs != 500 {
		t.Fatalf("%+v", st)
	}
	blue, err := s.AddTake(Take{Name: "azul", Kind: KindImage, File: paint(t, color.RGBA{0, 0, 255, 255})})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "blue", 4*time.Second, func() bool { return s.shows(blue.ID, 0, 0, 255) })

	// A copy goes on with all as it is, on air too.
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	if err := s.OpenPanel(first); err != ErrOnAir {
		t.Error("it was changed while recording")
	}
	if err := s.NewPanel("Deportes 2", true, nil); err != nil || s.State().Recording == nil || len(s.State().Takes) != 2 {
		t.Error("the copy", err)
	}
	s.StopRecording()
	until(t, "the recording ends", 5*time.Second, func() bool { return s.State().Recording == nil })

	// The first one comes back whole, and its files were kept.
	if err := s.OpenPanel(first); err != nil {
		t.Fatal(err)
	}
	st = s.State()
	if st.Name != "Noticias" || len(st.Takes) != 4 || st.FadeMs != 900 || len(st.Graphics) != 3 || st.Takes[0].Group != "Fotos" || len(st.Panels) != 3 {
		t.Fatalf("%+v", st.Panels)
	}
	until(t, "red", 4*time.Second, func() bool { return s.shows(img.ID, 255, 0, 0) })
	if _, err := os.Stat(logo); err != nil {
		t.Error("the logo went away")
	}

	// Back and forth, many times: nothing is left open.
	for range 6 {
		for _, p := range s.State().Panels[1:] {
			if err := s.OpenPanel(p.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, p := range s.State().Panels[1:] {
		if p.ID != first {
			if err := s.RemovePanel(p.ID); err != nil {
				t.Error(err)
			}
		}
	}
	if s.State().Panel != first {
		if err := s.OpenPanel(first); err != nil {
			t.Fatal(err)
		}
	}
	s.mu.Lock()
	n := len(s.open)
	s.mu.Unlock()
	if n != 4 {
		t.Errorf("%d are open", n)
	}
	if err := s.RemovePanel(first); err == nil {
		t.Error("the open one was removed")
	}
	set, err := Load(s.opt.Settings)
	if err != nil || set.Panel != first || len(set.Takes) != 4 {
		t.Errorf("%v %+v", err, set)
	}
}
