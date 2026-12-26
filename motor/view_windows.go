package motor

import (
	"unsafe"
)

// View is one source on its own, apart from the program, for an encoder of its own.
type View struct {
	h     uintptr
	video uintptr
}

// NewView draws a source with a height of its own, at the pace of the program. The source must outlive the view.
func (e *Engine) NewView(s Source, height int) *View {
	v := e.cfg.Video
	h := call("obs_view_create")
	if h == 0 {
		return nil
	}
	call("obs_view_set_source", h, 0, uintptr(s))
	info := videoInfo{module: str("libobs-d3d11"), fpsNum: uint32(v.FPS), fpsDen: 1, baseW: uint32(v.Width), baseH: uint32(v.Height),
		outW: uint32(height * v.Width / v.Height), outH: uint32(height), format: formatNV12, gpuConversion: 1, space: space709, colorRange: rangeTV, how: bicubic}
	video := call("obs_view_add2", h, uintptr(unsafe.Pointer(&info)))
	if video == 0 {
		call("obs_view_set_source", h, 0, 0)
		call("obs_view_destroy", h)
		return nil
	}
	return &View{h, video}
}

// Source changes what the view draws.
func (v *View) Source(s Source) { call("obs_view_set_source", v.h, 0, uintptr(s)) }

// Encodes gives the pictures of the view to an encoder that has not started.
func (v *View) Encodes(e Encoder) { call("obs_encoder_set_video", uintptr(e), v.video) }

// Close needs its encoders stopped.
func (v *View) Close() {
	call("obs_view_set_source", v.h, 0, 0)
	call("obs_view_remove", v.h)
	call("obs_view_destroy", v.h)
}

type callData struct {
	stack          uintptr
	size, capacity uintptr
	fixed          bool
}

// Replay keeps the last seconds in memory.
type Replay struct{ *Output }

// NewReplay keeps up to seconds, and never more than megabytes. dir is where Save leaves its files.
func NewReplay(name, dir string, seconds, megabytes int) *Replay {
	o := NewOutput("replay_buffer", name, Settings{"directory": dir, "format": name + "-%CCYY%MM%DD-%hh%mm%ss", "extension": "mp4", "allow_spaces": false, "max_time_sec": seconds, "max_size_mb": megabytes}, "", "")
	if o == nil {
		return nil
	}
	return &Replay{o}
}

// Save begins to write a file with what there is in memory, which goes on filling.
func (r *Replay) Save() {
	var cd callData
	call("proc_handler_call", call("obs_output_get_proc_handler", r.h), uintptr(unsafe.Pointer(str("save"))), uintptr(unsafe.Pointer(&cd)))
	call("bfree", cd.stack)
}

// Saved is the last file that is whole; empty while it is written.
func (r *Replay) Saved() string {
	var cd callData
	call("proc_handler_call", call("obs_output_get_proc_handler", r.h), uintptr(unsafe.Pointer(str("get_last_replay"))), uintptr(unsafe.Pointer(&cd)))
	defer func() { call("bfree", cd.stack) }()
	var p uintptr
	if !yes("calldata_get_string", uintptr(unsafe.Pointer(&cd)), uintptr(unsafe.Pointer(str("path"))), uintptr(unsafe.Pointer(&p))) {
		return ""
	}
	return text(p)
}
