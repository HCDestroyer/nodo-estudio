package estudio

import (
	"bytes"
	"image"
	"image/jpeg"
	"sync"
	"sync/atomic"
	"time"

	"nodo/estudio/motor"
)

// The small pictures cost: all the takes are drawn again and read back from the card. They are made only while a page looks
// at them, and fewer of them when the computer is short of strength.
const (
	sheetsEach  = 6 // a second
	sheetsLight = 2
	sheetWait   = 3 * time.Second
)

// small keeps the last sheet as JPEG, for all the pages that ask for it.
type small struct {
	mu    sync.Mutex
	of    *image.RGBA
	jpeg  []byte
	asked atomic.Int64 // when a page wanted one, in milliseconds
	rate  int
}

// Sheet is the small pictures of every take, in the order of the takes, SheetCols in a row, as JPEG. nil before the first.
func (s *Studio) Sheet() []byte {
	k := &s.small
	m := s.glance()
	if m == nil {
		return nil
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.of != m {
		var b bytes.Buffer
		if jpeg.Encode(&b, m, &jpeg.Options{Quality: 72}) != nil {
			return nil
		}
		k.of, k.jpeg = m, b.Bytes()
	}
	return k.jpeg
}

// glance is the last sheet. If nobody had looked for a while, it makes them come again at once.
func (s *Studio) glance() *image.RGBA {
	now := time.Now()
	if was := s.small.asked.Swap(now.UnixMilli()); now.UnixMilli()-was > sheetWait.Milliseconds() {
		s.mu.Lock()
		s.tendSheet(now)
		s.mu.Unlock()
	}
	return s.sheet.Load()
}

// tendSheet decides how many small pictures come. s.mu is held.
func (s *Studio) tendSheet(now time.Time) {
	rate := sheetsEach
	if s.set.Output.Light || s.pace.late() > 2 {
		rate = sheetsLight
	}
	s.easy.Store(rate == sheetsLight)
	if now.UnixMilli()-s.small.asked.Load() > sheetWait.Milliseconds() {
		rate = 0
	}
	if k := &s.small; rate != k.rate {
		k.rate = rate
		s.e.SheetRate(rate)
	}
}

// wayTo says how to draw a picture in a place of another size. Text stays sharp; the light way is the one of the card.
func wayTo(w, h int, inW, inH float32) int {
	if w == 0 || h == 0 {
		return motor.ScaleFast
	}
	k := min(inW/float32(w), inH/float32(h))
	switch {
	case k > .999 && k < 1.001:
		return motor.ScaleFast
	case k < .57:
		return motor.ScaleArea
	}
	return motor.ScaleBicubic
}

// sharpen chooses how a take is drawn: the window that it shows may have changed its size. On the engine's thread.
func (s *Studio) sharpen(o *one) {
	if o.item == 0 {
		return
	}
	w, h := o.src.Size()
	v, how := s.size(), motor.ScaleFast
	if !s.set.Output.Light {
		how = wayTo(w, h, float32(v.Width), float32(v.Height))
	}
	if how != o.how {
		o.how = how
		o.item.SetScale(how)
	}
}
