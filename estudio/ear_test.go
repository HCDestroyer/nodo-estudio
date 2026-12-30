package estudio

import (
	"image/color"
	"math"
	"testing"
	"time"
)

func TestEarHearsTheBeat(t *testing.T) {
	var e ear
	now, hits := time.Unix(0, 0), 0
	for i := range 200 { // 20 seconds at 120 beats a minute
		db := -20.0
		if i%5 == 0 {
			db = -8
		}
		if e.hits(db, now) {
			if hits++; i%5 != 0 {
				t.Errorf("a beat out of place, at %d", i)
			}
		}
		now = now.Add(100 * time.Millisecond)
	}
	if hits < 35 || hits > 40 {
		t.Errorf("%d beats of 40", hits)
	}
	e = ear{}
	for i := range 200 {
		if e.hits(-20+math.Sin(float64(i)/20), now) || (&ear{}).hits(-60, now) {
			t.Fatal("a beat where there is none")
		}
		now = now.Add(100 * time.Millisecond)
	}
}

func TestEarKnowsWhoSpeaks(t *testing.T) {
	var e ear
	now := time.Unix(1000, 0)
	last := ""
	say := func(sec float64, a, b float64) string {
		for range int(sec * 10) {
			now = now.Add(100 * time.Millisecond)
			if x := e.speaker(map[string]float64{"a": a, "b": b}, now); x != "" {
				last = x
			}
		}
		return last
	}
	if x := say(1, -20, -45); x != "a" {
		t.Error("the first one:", x)
	}
	if x := say(0.3, -45, -20); x != "a" {
		t.Error("a cough changes the camera:", x)
	}
	say(1, -20, -45)
	if x := say(3, -45, -18); x != "b" {
		t.Error("the other one:", x)
	}
	if x := say(1, -20, -22); x != "*" {
		t.Error("both at once:", x)
	}
	say(4, -20, -45)
	if x := say(3, -70, -70); x != "a" {
		t.Error("a short silence:", x)
	}
	if x := say(7, -70, -70); x != "*" {
		t.Error("nobody speaks:", x)
	}
	c := Cameras{Way: "x", Voices: []Voice{{Mic: "a", Take: "1"}, {Mic: "a", Take: "2"}, {Mic: "gone", Take: "1"}, {Mic: "b", Take: "2"}}, Wide: "9"}
	c.checkWay(func(s string) bool { return s == "1" || s == "2" }, func(s string) bool { return s != "gone" })
	if c.Way != WayTime || len(c.Voices) != 2 || c.Wide != "" || c.LeastSec != 3 || c.voice("b").Take != "2" || c.voice("*").some() {
		t.Errorf("%+v", c)
	}
}

// The camera goes to who speaks, and with the music it changes at a beat and never too soon.
func TestCamerasByEar(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	var ids []string
	for _, c := range []color.RGBA{{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}} {
		k, err := s.AddTake(Take{Name: "c", Kind: KindImage, File: paint(t, c)})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, k.ID)
	}
	until(t, "pictures", 5*time.Second, func() bool { return s.State().Has[ids[2]] })
	s.mu.Lock()
	s.set.Mics = []Mic{{ID: "ana", Name: "Ana"}, {ID: "beto", Name: "Beto"}} // only their levels are used
	s.mu.Unlock()
	a := s.State().Auto
	a.Cameras = Cameras{Way: WayVoice, Cut: true, LeastSec: 1, Wide: ids[2], Voices: []Voice{{Mic: "ana", Take: ids[0]}, {Mic: "beto", Take: ids[1]}}}
	if err := s.SetAuto(a); err != nil {
		t.Fatal(err)
	}
	if err := s.Pilot(PilotCameras); err != nil {
		t.Fatal(err)
	}
	hear := func(sec float64, ana, beto float32) {
		for range int(sec * 10) {
			s.mu.Lock()
			s.hear(map[string]float32{"ana": ana, "beto": beto}, time.Now())
			s.mu.Unlock()
			time.Sleep(100 * time.Millisecond)
		}
	}
	for _, c := range []struct {
		who       string
		ana, beto float32
		want      string
	}{{"ana", -20, -50, ids[0]}, {"beto", -50, -20, ids[1]}, {"both", -20, -20, ids[2]}} {
		hear(3, c.ana, c.beto)
		if p := s.State().Program; p != c.want {
			t.Errorf("%s speaks and %s is seen, not %s", c.who, p, c.want)
		}
	}
	_ = s.Pilot("")
	a.Cameras = Cameras{Way: WayBeat, Cut: true, LeastSec: 2, Steps: []Entry{{Take: ids[0], Seconds: 1}, {Take: ids[1], Seconds: 1}}}
	if err := s.SetAuto(a); err != nil {
		t.Fatal(err)
	}
	if err := s.Pilot(PilotCameras); err != nil {
		t.Fatal(err)
	}
	changes, last := 0, s.State().Program
	for i := range 100 {
		db := float32(-20)
		if i%5 == 0 {
			db = -6
		}
		hear(.1, db, -90)
		if p := s.State().Program; p != last {
			changes, last = changes+1, p
		}
	}
	if changes < 3 || changes > 6 {
		t.Errorf("%d changes in ten seconds", changes)
	}
}
