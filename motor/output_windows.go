package motor

import (
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Encoder compresses picture or sound.
type Encoder uintptr

func NewVideoEncoder(kind, name string, set Settings) Encoder {
	d := set.data()
	defer release(d)
	e := call("obs_video_encoder_create", uintptr(unsafe.Pointer(str(kind))), uintptr(unsafe.Pointer(str(name))), d, 0)
	if e != 0 {
		call("obs_encoder_set_video", e, call("obs_get_video"))
	}
	return Encoder(e)
}

func NewAudioEncoder(name string, kbps int) Encoder {
	d := Settings{"bitrate": kbps}.data()
	defer release(d)
	e := call("obs_audio_encoder_create", uintptr(unsafe.Pointer(str("ffmpeg_aac"))), uintptr(unsafe.Pointer(str(name))), d, 0, 0)
	if e != 0 {
		call("obs_encoder_set_audio", e, call("obs_get_audio"))
	}
	return Encoder(e)
}

func (e Encoder) Update(set Settings) {
	d := set.data()
	defer release(d)
	call("obs_encoder_update", uintptr(e), d)
}

func (e Encoder) Release() {
	if e != 0 {
		call("obs_encoder_release", uintptr(e))
	}
}

// Output takes the encoded program somewhere: a server or a file.
type Output struct {
	h, service uintptr
	id         uintptr
	trying     atomic.Bool
}

// outputs by number, for the signal the engine sends from its own threads when an attempt or a transmission ends.
var outputs struct {
	sync.Mutex
	cb   uintptr
	next uintptr
	m    map[uintptr]*Output
}

// watch hears the end of the output.
func (o *Output) watch() {
	outputs.Lock()
	defer outputs.Unlock()
	if outputs.cb == 0 {
		outputs.m = map[uintptr]*Output{}
		outputs.cb = windows.NewCallback(func(id, _ uintptr) uintptr {
			outputs.Lock()
			o := outputs.m[id]
			outputs.Unlock()
			if o != nil {
				o.trying.Store(false)
			}
			return 0
		})
	}
	outputs.next++
	o.id = outputs.next
	outputs.m[o.id] = o
	call("signal_handler_connect", call("obs_output_get_signal_handler", o.h), uintptr(unsafe.Pointer(str("stop"))), outputs.cb, o.id)
}

// NewOutput makes an output. server and key are only for those that go to a server.
func NewOutput(kind, name string, set Settings, server, key string) *Output {
	d := set.data()
	defer release(d)
	h := call("obs_output_create", uintptr(unsafe.Pointer(str(kind))), uintptr(unsafe.Pointer(str(name))), d, 0)
	if h == 0 {
		return nil
	}
	o := &Output{h: h}
	o.watch()
	if server != "" {
		s := Settings{"server": server, "key": key}.data()
		defer release(s)
		o.service = call("obs_service_create_private", uintptr(unsafe.Pointer(str("rtmp_custom"))), uintptr(unsafe.Pointer(str(name))), s)
		call("obs_output_set_service", h, o.service)
	}
	return o
}

// Start begins with these encoders, which other outputs may share. One that goes to a server only begins to call it: it must
// not be started again while Trying.
func (o *Output) Start(video, audio Encoder) bool {
	call("obs_output_set_video_encoder", o.h, uintptr(video))
	call("obs_output_set_audio_encoder", o.h, uintptr(audio), 0)
	o.trying.Store(true)
	ok := yes("obs_output_start", o.h)
	if !ok {
		o.trying.Store(false)
	}
	return ok
}

// Trying is true from a start until it ends, for whatever reason: also while the server has not answered.
func (o *Output) Trying() bool { return o.trying.Load() }

// SetReconnect makes the output try again when the server goes away.
func (o *Output) SetReconnect(times, seconds int) {
	call("obs_output_set_reconnect_settings", o.h, uintptr(times), uintptr(seconds))
}

func (o *Output) Stop()              { call("obs_output_stop", o.h) }
func (o *Output) ForceStop()         { call("obs_output_force_stop", o.h) }
func (o *Output) Active() bool       { return yes("obs_output_active", o.h) }
func (o *Output) Reconnecting() bool { return yes("obs_output_reconnecting", o.h) }
func (o *Output) Bytes() uint64      { return uint64(call("obs_output_get_total_bytes", o.h)) }
func (o *Output) Dropped() int       { return int(int32(call("obs_output_get_frames_dropped", o.h))) }
func (o *Output) Frames() int        { return int(int32(call("obs_output_get_total_frames", o.h))) }
func (o *Output) Error() string      { return text(call("obs_output_get_last_error", o.h)) }

// Release frees the output. Stop it first and wait until it is not active.
func (o *Output) Release() {
	call("signal_handler_disconnect", call("obs_output_get_signal_handler", o.h), uintptr(unsafe.Pointer(str("stop"))), outputs.cb, o.id)
	outputs.Lock()
	delete(outputs.m, o.id)
	outputs.Unlock()
	call("obs_output_release", o.h)
	if o.service != 0 {
		call("obs_service_release", o.service)
	}
}
