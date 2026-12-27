package estudio

import (
	"encoding/json"
	"image"
	"testing"
	"time"
)

// What the window asks to see drawn comes back as it will be on air, with what is see-through in it.
func TestDrafts(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	wait := func(n int) Drawn {
		t.Helper()
		for end := time.After(20 * time.Second); ; {
			select {
			case d := <-s.pictures():
				if d.N == n && inked(d.Picture, 0, 0, lookW, lookH) > 0 {
					return d
				}
			case <-end:
				t.Fatalf("draft %d never came", n)
			}
		}
	}
	lower := map[string]any{"id": "x", "kind": "lower", "style": "barra", "title": "Ana", "subtitle": "Conductora", "color": "#b8ff3d", "font": "modern", "x": 50, "y": 50, "size": 100, "motion": "none", "items": []any{}}
	ask := func(n int, way string, cells ...any) {
		t.Helper()
		b, _ := json.Marshal(cells)
		if err := s.SetDraft(Draft{N: n, Way: way, Cells: b}); err != nil {
			t.Fatal(err)
		}
	}
	began := time.Now()
	ask(1, "one", lower)
	d := wait(1)
	t.Logf("the first one took %v, its box is %v", time.Since(began), d.Box)
	if len(d.Box) != 4 || d.Box[2] < 5 || d.Box[2] > 60 || inked(d.Picture, 0, 0, lookW, 100) != 0 {
		t.Fatalf("box %v", d.Box)
	}
	lower["title"] = "Ana Lucía de los Ángeles"
	began = time.Now()
	ask(2, "one", lower)
	if e := wait(2); e.Box[2] <= d.Box[2] {
		t.Fatalf("it did not grow: %v, %v", d.Box, e.Box)
	}
	t.Logf("a change took %v", time.Since(began))

	// The place of the program is empty; what is over it is there.
	box := func(id, kind string, x, y, w, h float64) map[string]any {
		return map[string]any{"id": id, "kind": kind, "x": x, "y": y, "w": w, "h": h, "opacity": 100, "color": "#ff0000", "items": []any{}}
	}
	ask(3, "one", map[string]any{"id": "", "kind": "canvas", "items": []any{}, "motion": "none", "layers": []any{box("a", "box", 0, 0, 100, 100), box("p", "program", 0, 0, 78, 78), box("b", "box", 0, 0, 10, 10)}})
	d = wait(3)
	for _, p := range []struct{ x, y, alpha int }{{lookW / 2, lookH / 2, 0}, {lookW - 20, 20, 255}, {20, lookH - 20, 255}, {20, 20, 255}} {
		if a := d.Picture.RGBAAt(p.x, p.y).A; int(a) != p.alpha {
			t.Errorf("at %d,%d there is %d, not %d", p.x, p.y, a, p.alpha)
		}
	}

	ask(4, "many", lower, lower, lower, lower, lower)
	d = wait(4)
	for i, want := range []bool{true, true, true, true, true, false} {
		x, y := i%4*lookW/4, i/4*lookH/4
		if got := inked(d.Picture, x+4, y+4, x+lookW/4-4, y+lookH/4-4) > 0; got != want {
			t.Errorf("cell %d: %v", i, got)
		}
	}
	time.Sleep(300 * time.Millisecond)
	select {
	case d := <-s.pictures():
		t.Errorf("what stays still came again: %d", d.N)
	default:
	}
	if err := s.SetDraft(Draft{}); err != nil || s.draft.src != 0 || s.draft.stop != nil {
		t.Fatalf("it did not stop: %v", err)
	}
	if s.SetDraft(Draft{N: 1, Way: "x", Cells: []byte("[]")}) == nil {
		t.Fatal("a way that is not there")
	}
}

// inked counts the points that are not see-through.
func inked(m *image.RGBA, x0, y0, x1, y1 int) (n int) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if m.RGBAAt(x, y).A > 20 {
				n++
			}
		}
	}
	return n
}
