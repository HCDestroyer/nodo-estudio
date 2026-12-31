package estudio

import (
	"image/color"
	"math/rand/v2"
	"testing"
	"time"
)

// Joints, soft edges and cloths that come and go without waiting, and an engine that is closed in the middle of it.
func TestMeltAndKeyInAHurry(t *testing.T) {
	s := engine(t, defaults())
	closed := false
	defer func() {
		if !closed {
			s.Close()
		}
	}()
	var ids []string
	for _, c := range []color.RGBA{{220, 220, 220, 255}, {200, 30, 30, 255}, {20, 180, 60, 255}} {
		k, err := s.AddTake(Take{Name: "c", Kind: KindImage, File: paint(t, c)})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, k.ID)
	}
	mix, err := s.AddTake(Take{Name: "m", Kind: KindMix, Layout: "side", Parts: ids[:2]})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Go(mix.ID, true)
	layouts := []string{"side", "three", "four", "corner"}
	changes := 0
	for end := time.Now().Add(4 * time.Second); time.Now().Before(end); changes++ {
		at := placesOf(layouts[rand.IntN(len(layouts))])
		var parts []string
		for i := range at {
			parts = append(parts, ids[rand.IntN(len(ids))])
			switch rand.IntN(5) {
			case 0:
				at[i].Key = &Key{Color: "#14b43c", Near: rand.Float64() * 100, Smooth: rand.Float64() * 100, Spill: 10}
			case 1:
				at[i].Look = &Look{Soft: rand.Float64() * 100, Shape: "circle"}
			case 2:
				at[i].Hidden = true
			}
		}
		if rand.IntN(3) == 0 {
			err = s.TryPlaces(mix.ID, parts, at, "", rand.Float64()*mostBlend)
		} else {
			err = s.SetPlaces(mix.ID, parts, at, "#123456", rand.Float64()*mostBlend)
		}
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Duration(rand.IntN(12)) * time.Millisecond)
	}
	if changes < 10 { // a computer that is busy makes less
		t.Errorf("only %d changes", changes)
	}
	closed = true
	s.Close()
}
