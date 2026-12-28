package motor

import (
	"image"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Small pictures of every take: they are drawn together in one sheet of cells, a few times a second.
const (
	CellW, CellH = 320, 180
	SheetCols    = 4
	SheetRows    = 9
	sheetW       = CellW * SheetCols
	sheetH       = CellH * SheetRows
	gsRGBA       = 3
	gsBGRA       = 5
)

type graphics struct {
	mu      sync.Mutex
	cells   []Source // what goes in each cell of the sheet
	every   int      // frames between sheets
	onSheet func(*image.RGBA)

	// Only the library's graphics thread touches these.
	tex, stage uintptr
	frame      int
	staged     bool

	showCb, tickCb uintptr
	shows          map[uintptr]*Monitor
	last           uintptr
}

// Sheet asks for the sheet of small pictures, perSecond times a second. fn gets it on its own goroutine.
func (e *Engine) Sheet(perSecond int, fn func(*image.RGBA)) {
	g := &e.graph
	sheets := make(chan *image.RGBA, 1)
	go func() {
		for s := range sheets {
			fn(s)
		}
	}()
	g.mu.Lock()
	g.every = e.each(perSecond)
	g.onSheet = func(s *image.RGBA) {
		select {
		case sheets <- s:
		default: // still busy with the last one
		}
	}
	g.mu.Unlock()
	if g.tickCb == 0 {
		g.tickCb = windows.NewCallback(func(_, _ uintptr) uintptr { e.tick(); e.tickLook(); e.tickMove(); e.tickSeats(); return 0 })
		call("obs_add_tick_callback", g.tickCb, 0)
	}
}

func (e *Engine) each(perSecond int) int {
	if perSecond <= 0 {
		return 0
	}
	return max(1, e.cfg.Video.FPS/perSecond)
}

// SheetRate changes how many sheets come each second; with 0 none does, until it is asked for again.
func (e *Engine) SheetRate(perSecond int) {
	e.graph.mu.Lock()
	e.graph.every = e.each(perSecond)
	e.graph.mu.Unlock()
}

// SetCells says which source goes in each cell. Any thread; the sources must outlive the change (see Settle).
func (e *Engine) SetCells(s []Source) {
	e.graph.mu.Lock()
	e.graph.cells = append([]Source(nil), s...)
	e.graph.mu.Unlock()
}

// draw paints a source of the size of the picture in the current target.
func (e *Engine) draw(s Source, x, y, w, h int) {
	v := e.cfg.Video
	call("gs_set_viewport", uintptr(x), uintptr(y), uintptr(w), uintptr(h))
	call("gs_ortho", 0, f32(float32(v.Width)), 0, f32(float32(v.Height)), f32(-100), f32(100))
	call("obs_source_video_render", uintptr(s))
}

func (e *Engine) tick() {
	g := &e.graph
	g.frame++
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.onSheet == nil || (g.every == 0 || g.frame%g.every != 0) && !g.staged {
		return
	}
	call("obs_enter_graphics")
	defer call("obs_leave_graphics")
	if g.staged { // the picture asked for in the frame before is here by now
		g.staged = false
		var ptr uintptr
		var line uint32
		if yes("gs_stagesurface_map", g.stage, uintptr(unsafe.Pointer(&ptr)), uintptr(unsafe.Pointer(&line))) {
			high := min((len(g.cells)+SheetCols-1)/SheetCols, SheetRows) * CellH // only the rows that are used
			img := image.NewRGBA(image.Rect(0, 0, sheetW, high))
			src := unsafe.Slice(*(**byte)(unsafe.Pointer(&ptr)), int(line)*sheetH)
			for y := range high {
				copy(img.Pix[y*img.Stride:(y+1)*img.Stride], src[y*int(line):])
			}
			call("gs_stagesurface_unmap", g.stage)
			g.onSheet(img)
		}
		return
	}
	if g.tex == 0 {
		g.tex = call("gs_texrender_create", gsRGBA, 0)
		g.stage = call("gs_stagesurface_create", sheetW, sheetH, gsRGBA)
	}
	call("gs_texrender_reset", g.tex)
	if !yes("gs_texrender_begin", g.tex, sheetW, sheetH) {
		return
	}
	black := [4]float32{0, 0, 0, 1}
	call("gs_clear", 1, uintptr(unsafe.Pointer(&black)), 0, 0)
	call("gs_blend_state_push")
	call("gs_blend_function", 1, 0)
	for i, s := range g.cells {
		if s != 0 && i < SheetCols*SheetRows {
			e.draw(s, i%SheetCols*CellW, i/SheetCols*CellH, CellW, CellH)
		}
	}
	call("gs_blend_state_pop")
	call("gs_texrender_end", g.tex)
	call("gs_stage_texture", g.stage, call("gs_texrender_get_texture", g.tex))
	g.staged = true
}

// Monitor shows a source, or the program, in a window.
type Monitor struct {
	e       *Engine
	id      uintptr
	display uintptr
	mu      sync.Mutex
	src     Source // 0 is the program
}

type window struct {
	hwnd                             uintptr
	cx, cy, buffers, format, z, card uint32
}

// NewMonitor opens a monitor in a window of this program. The window's thread must be free to answer.
func (e *Engine) NewMonitor(hwnd uintptr, w, h int) *Monitor {
	g := &e.graph
	if g.showCb == 0 {
		g.shows = map[uintptr]*Monitor{}
		g.showCb = windows.NewCallback(func(id, cx, cy uintptr) uintptr {
			g.mu.Lock()
			m := g.shows[id]
			g.mu.Unlock()
			if m != nil {
				m.paint(int(uint32(cx)), int(uint32(cy)))
			}
			return 0
		})
	}
	win := window{hwnd: hwnd, cx: uint32(w), cy: uint32(h), format: gsBGRA}
	d := call("obs_display_create", uintptr(unsafe.Pointer(&win)), 0)
	if d == 0 {
		return nil
	}
	g.mu.Lock()
	g.last++
	m := &Monitor{e: e, id: g.last, display: d}
	g.shows[m.id] = m
	g.mu.Unlock()
	call("obs_display_add_draw_callback", d, g.showCb, m.id)
	return m
}

// Show changes what the monitor shows; 0 is the program. Any thread.
func (m *Monitor) Show(s Source) {
	m.mu.Lock()
	m.src = s
	m.mu.Unlock()
}

func (m *Monitor) paint(cx, cy int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	call("gs_viewport_push")
	call("gs_projection_push")
	if m.src != 0 {
		m.e.draw(m.src, 0, 0, cx, cy)
	} else {
		v := m.e.cfg.Video
		call("gs_set_viewport", 0, 0, uintptr(cx), uintptr(cy))
		call("gs_ortho", 0, f32(float32(v.Width)), 0, f32(float32(v.Height)), f32(-100), f32(100))
		call("obs_render_main_texture")
	}
	call("gs_projection_pop")
	call("gs_viewport_pop")
}

func (m *Monitor) Resize(w, h int) { call("obs_display_resize", m.display, uintptr(w), uintptr(h)) }
func (m *Monitor) Enable(on bool)  { call("obs_display_set_enabled", m.display, flag(on)) }

func (m *Monitor) Close() {
	call("obs_display_remove_draw_callback", m.display, m.e.graph.showCb, m.id)
	call("obs_display_destroy", m.display)
	m.e.graph.mu.Lock()
	delete(m.e.graph.shows, m.id)
	m.e.graph.mu.Unlock()
}

func (e *Engine) stopGraphics() {
	g := &e.graph
	if g.tickCb != 0 {
		call("obs_remove_tick_callback", g.tickCb, 0)
	}
	if g.tex != 0 {
		call("obs_enter_graphics")
		call("gs_texrender_destroy", g.tex)
		call("gs_stagesurface_destroy", g.stage)
		call("obs_leave_graphics")
	}
	stopShapes()
	e.Look(0, 0, 0, Glass, nil)
	call("obs_enter_graphics")
	e.freeLook()
	call("obs_leave_graphics")
}
