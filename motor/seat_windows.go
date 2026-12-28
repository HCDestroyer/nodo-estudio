package motor

import "sync"

// Seat is where an item goes for a picture of some size.
type Seat struct {
	At    Rect
	Cut   [4]int32 // of the picture, in its own pixels: left, top, right and bottom
	Scale int
	Out   bool // nothing of it is seen, but it is still heard
}

// seats are the items that go to their place again when their picture changes its size.
type seats struct {
	mu  sync.Mutex
	all map[Item]*seated
}

type seated struct {
	src  Source
	w, h int
	to   func(w, h int) Seat
}

// Seat puts an item where a function says for the size of its picture, now and before the first frame that has another one. The
// function is called from any thread.
func (e *Engine) Seat(i Item, src Source, to func(w, h int) Seat) {
	s := &e.seats
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.all == nil {
		s.all = map[Item]*seated{}
	}
	x := &seated{src: src, to: to}
	x.w, x.h = src.Size()
	s.all[i] = x
	x.put(i)
}

// Unseat forgets an item. Before it is taken out of its scene.
func (e *Engine) Unseat(i Item) {
	e.seats.mu.Lock()
	delete(e.seats.all, i)
	e.seats.mu.Unlock()
}

func (e *Engine) tickSeats() {
	s := &e.seats
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, x := range s.all {
		if w, h := x.src.Size(); w != x.w || h != x.h {
			x.w, x.h = w, h
			x.put(i)
		}
	}
}

func (x *seated) put(i Item) {
	if x.w <= 0 || x.h <= 0 { // it has no picture
		return
	}
	to := x.to(x.w, x.h)
	if to.Out {
		to.At, to.Cut = Rect{X: -16, Y: -16, W: 1, H: 1}, [4]int32{}
	}
	i.Stretch(to.At, to.Cut)
	i.SetScale(to.Scale)
}
