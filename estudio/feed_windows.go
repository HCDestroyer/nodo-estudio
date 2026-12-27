package estudio

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"time"
)

// Tick is what the window of this computer needs to draw again. What did not change is nil.
type Tick struct {
	State  json.RawMessage
	Levels json.RawMessage
	Sheet  *image.RGBA // the small pictures of the takes, SheetCols in a row
	Drawn  *Drawn      // what the window asked to see drawn
}

// Feed tells the window what changes, ten times a second at the most, until ctx ends or send says no. The small pictures are
// made only while look says that they are seen. Everything of a moment goes together: the window is drawn once for all of it.
func (v *Server) Feed(ctx context.Context, look func() bool, send func(Tick) bool) {
	defer v.s.quiet()
	v.pages.Add(1)
	defer v.pages.Add(-1)
	var last, heard []byte
	var seen *image.RGBA
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for i := 0; ; i++ {
		var k Tick
		if i%2 == 0 {
			st := v.s.State()
			st.Native = true
			if b, err := json.Marshal(st); err == nil && !bytes.Equal(b, last) {
				last, k.State = b, b
			}
		}
		if i%2 == 0 || !v.s.easy.Load() { // on a computer short of strength the meters move five times a second
			if b, err := json.Marshal(v.s.Levels()); err == nil && !bytes.Equal(b, heard) {
				heard, k.Levels = b, b
			}
			if look() {
				if m := v.s.glance(); m != nil && m != seen {
					seen, k.Sheet = m, m
				}
			}
		}
		if (k.State != nil || k.Levels != nil || k.Sheet != nil) && !send(k) {
			return
		}
		for waiting := true; waiting; {
			select {
			case <-ctx.Done():
				return
			case <-v.s.stop:
				return
			case d := <-v.s.pictures(): // it does not wait: someone is moving it
				if !send(Tick{Drawn: &d}) {
					return
				}
			case <-t.C:
				waiting = false
			}
		}
	}
}

// Answer does what the window asks: a deed of the page, or one of the readings that the page makes by GET.
func (v *Server) Answer(raw []byte) (any, error) {
	var q struct {
		deed
		Get string `json:"get"`
	}
	if err := json.Unmarshal(raw, &q); err != nil {
		return nil, ErrInvalid
	}
	switch q.Get {
	case "":
		return v.do(q.deed)
	case "stats":
		return v.s.Stats(), nil
	case "devices":
		return v.s.Devices(), nil
	}
	return nil, errUnknown
}
