package estudio

import (
	"fmt"
	"os"
	"testing"
	"time"
)

// With NODO_NITIDEZ=<picture> it leaves a frame drawn in each way, to be compared.
func TestSharpWays(t *testing.T) {
	file := os.Getenv("NODO_NITIDEZ")
	if file == "" {
		t.Skip("only to measure")
	}
	s := engine(t, defaults())
	defer s.Close()
	k, err := s.AddTake(Take{Name: "texto", Kind: KindImage, File: file})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "the picture", 5*time.Second, func() bool { return s.State().Has[k.ID] })
	if err := s.ShowGraphic("names", false); err != nil {
		t.Fatal(err)
	}
	if err := s.Go(k.ID, true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	for _, how := range []int{0, 2, 4, 5} {
		s.mu.Lock()
		s.e.Do(func() { s.open[k.ID].item.SetScale(how) })
		s.mu.Unlock()
		time.Sleep(300 * time.Millisecond)
		if err := s.StartRecording(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(3 * time.Second)
		frame(t, s.StopRecording(), "00:00:02.5", fmt.Sprintf("nitidez-%s-%d", os.Getenv("NODO_NOMBRE"), how))
	}
}
