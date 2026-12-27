package motor

import (
	"sync"
	"unsafe"
)

// moves is what goes from one place of the picture to another, a step in each frame.
type moves struct {
	mu          sync.Mutex
	item        Item
	from, to    Rect
	at, frames  int
	now         Rect
	fill, begun bool
}

// Move takes an item of a scene to a place in ms milliseconds, from where it is now. With fill it covers the place.
func (e *Engine) Move(i Item, to Rect, fill bool, ms int) {
	m := &e.move
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.item != i || !m.begun {
		v := e.cfg.Video
		m.item, m.now, m.begun = i, Rect{0, 0, float32(v.Width), float32(v.Height)}, true
	}
	m.from, m.to, m.fill, m.at, m.frames = m.now, to, fill, 0, max(1, ms*e.cfg.Video.FPS/1000)
}

func (e *Engine) tickMove() {
	m := &e.move
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.begun || m.at >= m.frames {
		return
	}
	m.at++
	k := float32(m.at) / float32(m.frames)
	k = k * k * (3 - 2*k) // it starts and ends softly
	mid := func(a, b float32) float32 { return a + (b-a)*k }
	m.now = Rect{mid(m.from.X, m.to.X), mid(m.from.Y, m.to.Y), mid(m.from.W, m.to.W), mid(m.from.H, m.to.H)}
	if m.at == m.frames {
		m.now = m.to
	}
	m.item.Place(m.now, m.fill)
}

// Place puts an item inside r: whole or, with fill, covering it.
func (i Item) Place(r Rect, fill bool) {
	pos, size, how := vec2{r.X, r.Y}, vec2{r.W, r.H}, uintptr(fitInside)
	if fill {
		how = fitOutside
	}
	call("obs_sceneitem_defer_update_begin", uintptr(i))
	call("obs_sceneitem_set_pos", uintptr(i), uintptr(unsafe.Pointer(&pos)))
	call("obs_sceneitem_set_bounds_type", uintptr(i), how)
	call("obs_sceneitem_set_bounds", uintptr(i), uintptr(unsafe.Pointer(&size)))
	call("obs_sceneitem_set_bounds_crop", uintptr(i), flag(fill))
	call("obs_sceneitem_defer_update_end", uintptr(i))
}

// Stretch puts what is left of an item, once cut, exactly in r. The cut is in pixels: left, top, right and bottom.
func (i Item) Stretch(r Rect, cut [4]int32) {
	pos, size := vec2{r.X, r.Y}, vec2{r.W, r.H}
	call("obs_sceneitem_defer_update_begin", uintptr(i))
	call("obs_sceneitem_set_crop", uintptr(i), uintptr(unsafe.Pointer(&cut)))
	call("obs_sceneitem_set_pos", uintptr(i), uintptr(unsafe.Pointer(&pos)))
	call("obs_sceneitem_set_bounds_type", uintptr(i), stretch)
	call("obs_sceneitem_set_bounds", uintptr(i), uintptr(unsafe.Pointer(&size)))
	call("obs_sceneitem_set_bounds_crop", uintptr(i), 0)
	call("obs_sceneitem_defer_update_end", uintptr(i))
}

// ToBottom puts an item under all the others of its scene.
func (i Item) ToBottom() { call("obs_sceneitem_set_order_position", uintptr(i), 0) }
