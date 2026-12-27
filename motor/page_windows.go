package motor

import (
	"image"
	"sync"
	"unsafe"
)

// Back is what is behind a picture.
type Back [4]float32

var (
	White = Back{1, 1, 1, 1} // a page without a background is written for a white one
	Black = Back{0, 0, 0, 1}
	Glass = Back{} // what is see-through stays so
)

// look is the large picture of one source, for whoever is using the page that is in it.
type look struct {
	mu     sync.Mutex
	src    Source // held with a reference of its own
	wants  bool
	w, h   int
	back   Back
	onLook func(*image.RGBA)

	// Only the library's graphics thread touches these.
	tex, stage uintptr
	tw, th     int
	staged     bool
}

// Look chooses the source of the large picture; 0 is none. Each picture must be asked for.
func (e *Engine) Look(s Source, w, h int, back Back, fn func(*image.RGBA)) {
	l := &e.look
	l.mu.Lock()
	old := l.src
	l.src, l.w, l.h, l.back, l.onLook, l.wants = 0, w, h, back, fn, false
	if s != 0 {
		l.src = Source(call("obs_source_get_ref", uintptr(s)))
	}
	l.mu.Unlock()
	old.Release()
}

// LookNow asks for one picture more.
func (e *Engine) LookNow() {
	e.look.mu.Lock()
	e.look.wants = true
	e.look.mu.Unlock()
}

func (e *Engine) tickLook() {
	l := &e.look
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.src == 0 {
		l.staged = false
		return
	}
	if !l.wants && !l.staged {
		return
	}
	call("obs_enter_graphics")
	defer call("obs_leave_graphics")
	if l.staged {
		l.staged = false
		var ptr uintptr
		var line uint32
		if yes("gs_stagesurface_map", l.stage, uintptr(unsafe.Pointer(&ptr)), uintptr(unsafe.Pointer(&line))) {
			img := image.NewRGBA(image.Rect(0, 0, l.tw, l.th))
			src := unsafe.Slice(*(**byte)(unsafe.Pointer(&ptr)), int(line)*l.th)
			for y := range l.th {
				copy(img.Pix[y*img.Stride:(y+1)*img.Stride], src[y*int(line):])
			}
			call("gs_stagesurface_unmap", l.stage)
			l.onLook(img)
		}
		return
	}
	w, h := l.src.Size()
	if w == 0 || h == 0 {
		return // it has no picture yet: it stays asked for
	}
	if l.tex == 0 || l.tw != l.w || l.th != l.h {
		e.freeLook()
		l.tw, l.th = l.w, l.h
		l.tex = call("gs_texrender_create", gsRGBA, 0)
		l.stage = call("gs_stagesurface_create", uintptr(l.tw), uintptr(l.th), gsRGBA)
	}
	call("gs_texrender_reset", l.tex)
	if !yes("gs_texrender_begin", l.tex, uintptr(l.tw), uintptr(l.th)) {
		return
	}
	back := l.back
	call("gs_clear", 1, uintptr(unsafe.Pointer(&back)), 0, 0)
	call("gs_ortho", 0, f32(float32(w)), 0, f32(float32(h)), f32(-100), f32(100))
	call("gs_blend_state_push")
	call("gs_blend_function", 1, 6) // what the page gives comes multiplied already
	call("obs_source_video_render", uintptr(l.src))
	call("gs_blend_state_pop")
	call("gs_texrender_end", l.tex)
	call("gs_stage_texture", l.stage, call("gs_texrender_get_texture", l.tex))
	l.wants, l.staged = false, true
}

// freeLook needs the graphics.
func (e *Engine) freeLook() {
	if l := &e.look; l.tex != 0 {
		call("gs_texrender_destroy", l.tex)
		call("gs_stagesurface_destroy", l.stage)
		l.tex, l.stage = 0, 0
	}
}

// Modifiers of a touch or a key.
const (
	HoldShift = 1 << 1
	HoldCtrl  = 1 << 2
	HoldAlt   = 1 << 3
	HoldLeft  = 1 << 4
)

type mouseEvent struct {
	mods uint32
	x, y int32
}

type keyEvent struct {
	mods                 uint32
	_                    uint32
	text                 *byte
	nativeMods, scan, vk uint32
	_                    uint32
}

// These touch what a source shows, as a page. Any thread.

func (s Source) MouseMove(x, y, mods int, left bool) {
	ev := mouseEvent{uint32(mods), int32(x), int32(y)}
	call("obs_source_send_mouse_move", uintptr(s), uintptr(unsafe.Pointer(&ev)), flag(left))
}

func (s Source) MousePress(x, y, mods int, up bool, clicks int) {
	ev := mouseEvent{uint32(mods), int32(x), int32(y)}
	call("obs_source_send_mouse_click", uintptr(s), uintptr(unsafe.Pointer(&ev)), 0, flag(up), uintptr(clicks))
}

func (s Source) Wheel(x, y, mods, dx, dy int) {
	ev := mouseEvent{uint32(mods), int32(x), int32(y)}
	call("obs_source_send_mouse_wheel", uintptr(s), uintptr(unsafe.Pointer(&ev)), uintptr(dx), uintptr(dy))
}

func (s Source) Focus(on bool) { call("obs_source_send_focus", uintptr(s), flag(on)) }

// Key presses or lets go of a key of Windows; words is what it writes, if anything.
func (s Source) Key(vk int, words string, mods int, up bool) {
	ev := keyEvent{mods: uint32(mods), text: str(words), vk: uint32(vk)}
	call("obs_source_send_key_click", uintptr(s), uintptr(unsafe.Pointer(&ev)), flag(up))
}

// Press touches a button of the settings of a source.
func (s Source) Press(button string) bool {
	props := call("obs_source_properties", uintptr(s))
	if props == 0 {
		return false
	}
	defer call("obs_properties_destroy", props)
	p := call("obs_properties_get", props, uintptr(unsafe.Pointer(str(button))))
	if p == 0 {
		return false
	}
	call("obs_property_button_clicked", p, uintptr(s))
	return true
}
