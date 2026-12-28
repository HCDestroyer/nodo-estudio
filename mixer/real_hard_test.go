package mixer

import (
	"context"
	"image"
	"image/jpeg"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Hard on a real mixer that is not on air nor recording, by USB or, with ATEM=address, by the network:
// ATEM_DURO=1 go test -run RealHard -v ./mixer
// Its cameras change all the time while heavy pictures are loaded, orders come about things that do not exist, and it is opened
// and closed many times. At the end it is as it was, and the pictures that it had were never touched.
func TestRealHard(t *testing.T) {
	if os.Getenv("ATEM_DURO") == "" {
		t.Skip("no mixer")
	}
	noise, big := rand.New(rand.NewPCG(1, 1)), image.NewRGBA(image.Rect(0, 0, 8000, 6000))
	for i := range big.Pix {
		big.Pix[i] = byte(noise.Uint32())
	}
	file := filepath.Join(t.TempDir(), "big.jpg")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, big, nil); err != nil {
		t.Fatal(err)
	}
	f.Close()

	var now State
	var told chan State
	var orders chan Order
	var end chan error
	var stop context.CancelFunc
	open := func() {
		var ctx context.Context
		ctx, stop = context.WithCancel(context.Background())
		orders, told, end = make(chan Order, 8), make(chan State, 5000), make(chan error, 1)
		o, c, e := orders, told, end
		now = State{}
		go func() {
			tell := func(s State) { c <- s }
			if to := os.Getenv("ATEM"); to != "" {
				e <- Net(ctx, to, o, tell)
			} else {
				e <- usbProcess(ctx, o, tell)
			}
		}()
	}
	until := func(what string, ok func(State) bool) bool {
		t.Helper()
		for !ok(now) {
			select {
			case now = <-told:
			case err := <-end:
				t.Errorf("%s: it ended: %v", what, err)
				return false
			case <-time.After(12 * time.Second):
				t.Errorf("not in time: %s: %d %d %+v", what, now.Program, now.Preview, now.Stills)
				return false
			}
		}
		return true
	}
	whole := func(s State) bool { return s.Stills.Room > 0 && s.Program > 0 && len(s.Sounds) > 0 }

	again := 0 // it may refuse the first time, with another connection just closed: the studio insists, and so does this
	opens := func() bool {
		for open(); !whole(now); {
			select {
			case now = <-told:
			case err := <-end:
				if again++; again > 5 {
					t.Errorf("it does not open: %v", err)
					return false
				}
				time.Sleep(2 * time.Second)
				open()
			case <-time.After(12 * time.Second):
				t.Error("it does not open in time")
				return false
			}
		}
		return true
	}
	var worst time.Duration
	for range 8 {
		began := time.Now()
		if !opens() {
			return
		}
		worst = max(worst, time.Since(began))
		stop()
		<-end
	}
	t.Logf("opened 8 times, the slowest in %v, %d more tries", worst.Round(time.Millisecond), again)

	if !opens() {
		return
	}
	defer func() { stop() }()
	was := now
	mine := func(s State) (m []Kept) {
		return slices.DeleteFunc(slices.Clone(s.Stills.Kept), func(k Kept) bool { return k.Name != "Nodo dura" })
	}
	others := func(s State) (m []Kept) {
		return slices.DeleteFunc(slices.Clone(s.Stills.Kept), func(k Kept) bool { return k.Name == "Nodo dura" })
	}
	if len(mine(was)) > 0 {
		t.Fatalf("there are pictures of another time: %+v", was.Stills)
	}
	defer func() {
		orders <- Order{Do: Program, Input: was.Program}
		orders <- Order{Do: Preview, Input: was.Preview}
		orders <- Order{Do: Choose, Input: max(was.Stills.Chosen, 0)}
		for _, k := range mine(now) {
			orders <- Order{Do: Drop, Input: k.N}
		}
		until("all as it was", func(s State) bool {
			return s.Program == was.Program && s.Preview == was.Preview && s.Stills.Chosen == was.Stills.Chosen && s.Stills.Over == was.Stills.Over &&
				slices.Equal(s.Stills.Kept, was.Stills.Kept) && slices.Equal(s.Sounds, was.Sounds)
		})
	}()

	worst = 0
	cuts, at := 0, time.Now()
	for n := range 3 {
		orders <- Order{Do: Load, File: file, Name: "Nodo dura", Where: WhereFull}
		if !until("it goes", func(s State) bool { return s.Stills.Sending >= 0 }) {
			return
		}
		for i := 0; now.Stills.Sending >= 0 || len(mine(now)) != n+1; i++ {
			to, asked := 1+i%4, time.Now()
			orders <- Order{Do: Program, Input: to}
			if !until("the camera", func(s State) bool { return s.Program == to }) {
				return
			}
			worst = max(worst, time.Since(asked))
			cuts++
			if now.Stills.Failed || time.Since(at) > 60*time.Second {
				t.Errorf("a picture did not arrive: %+v", now.Stills)
				return
			}
		}
	}
	t.Logf("3 pictures and %d cuts in %v, the slowest in %v", cuts, time.Since(at).Round(time.Millisecond), worst.Round(time.Millisecond))
	if worst > time.Second {
		t.Errorf("a cut waited %v", worst)
	}

	// 256 and 65536 are zero for a mixer that keeps them in one or two bytes: the picture of somebody else.
	strange := []int{-1, was.Stills.Room, 255, 256, 512, 65536, 1 << 30}
	for i := range 300 {
		orders <- []Order{{Do: Drop, Input: strange[i%7]}, {Do: Choose, Input: strange[i%7]}, {Do: Preview, Input: 1 + i%4}, {Do: "nothing"}, {Do: Program, Input: 65536 + 1000}, {Do: Load, File: "none"}}[noise.IntN(6)]
	}
	orders <- Order{Do: Program, Input: 2}
	orders <- Order{Do: Preview, Input: 4}
	until("the last thing asked", func(s State) bool { return s.Program == 2 && s.Preview == 4 && s.Stills.Sending < 0 })
	time.Sleep(time.Second)
	for len(told) > 0 {
		now = <-told
	}
	if !slices.Equal(others(now), others(was)) || len(mine(now)) != 3 || now.Program != 2 {
		t.Errorf("it is not as it was asked: %+v", now)
	}
}
