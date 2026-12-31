package motor

import (
	"encoding/json"
	"unsafe"
)

// Source is something that gives picture or sound: a camera, a file, a microphone, a whole scene.
type Source uintptr

// Settings of a source, output or encoder, as the library names them.
type Settings map[string]any

func (s Settings) data() uintptr {
	b, err := json.Marshal(s)
	if s == nil || err != nil {
		b = []byte("{}")
	}
	return data(string(b))
}

// NewSource makes a source of the given kind; 0 when the library does not know it.
func NewSource(kind, name string, set Settings) Source {
	d := set.data()
	defer release(d)
	return Source(call("obs_source_create_private", uintptr(unsafe.Pointer(str(kind))), uintptr(unsafe.Pointer(str(name))), d))
}

func (s Source) Update(set Settings) {
	d := set.data()
	defer release(d)
	call("obs_source_update", uintptr(s), d)
}

func (s Source) Release() {
	if s != 0 {
		call("obs_source_release", uintptr(s))
	}
}

// Filter puts a filter of the library over the source, after those it has. It is taken away with Unfilter.
func (s Source) Filter(kind string, set Settings) Source {
	f := NewSource(kind, "filter", set)
	if f != 0 {
		call("obs_source_filter_add", uintptr(s), uintptr(f))
	}
	return f
}

func (s Source) Unfilter(f Source) {
	call("obs_source_filter_remove", uintptr(s), uintptr(f))
	f.Release()
}

// Size of the picture; zero while there is none.
func (s Source) Size() (int, int) {
	return int(uint32(call("obs_source_get_width", uintptr(s)))), int(uint32(call("obs_source_get_height", uintptr(s))))
}

// Turn shows a video turned to the right, in degrees. The library counts them to the left.
func (s Source) Turn(degrees int) {
	call("obs_source_set_async_rotation", uintptr(s), uintptr((360-degrees)%360))
}

// Time is where a signal or a file is, in milliseconds: it stands still when nothing new comes.
func (s Source) Time() int64 { return int64(call("obs_source_media_get_time", uintptr(s))) }

// Length of a file, in milliseconds; 0 while it is not known.
func (s Source) Length() int64 { return int64(call("obs_source_media_get_duration", uintptr(s))) }

// What Media can say.
const (
	MediaStopped = 5
	MediaEnded   = 6
	MediaError   = 7
)

// Media says how the playing goes.
func (s Source) Media() int { return int(uint32(call("obs_source_media_get_state", uintptr(s)))) }

func (s Source) Pause(on bool) { call("obs_source_media_play_pause", uintptr(s), flag(on)) }

// Active keeps a source as if it were on air: a video does not start again when it comes back.
func (s Source) Active(on bool) {
	if on {
		call("obs_source_inc_active", uintptr(s))
	} else {
		call("obs_source_dec_active", uintptr(s))
	}
}

// Seek takes a file to a moment of it, also while it is paused.
func (s Source) Seek(ms int) { call("obs_source_media_set_time", uintptr(s), uintptr(ms)) }

// Restart opens a signal or a file again.
func (s Source) Restart() { call("obs_source_media_restart", uintptr(s)) }

// Keep holds the source running while nobody looks at it, so a camera is ready when it is needed.
func (s Source) Keep(on bool) {
	if on {
		call("obs_source_inc_showing", uintptr(s))
	} else {
		call("obs_source_dec_showing", uintptr(s))
	}
}

func (s Source) SetVolume(v float32) { call("obs_source_set_volume", uintptr(s), f32(v)) }
func (s Source) SetMuted(m bool)     { call("obs_source_set_muted", uintptr(s), flag(m)) }

// SetDelay moves the sound of the source later (or earlier) than its picture.
func (s Source) SetDelay(ms int) {
	call("obs_source_set_sync_offset", uintptr(s), uintptr(int64(ms)*1_000_000))
}

// SetChannel puts a source on one of the program's channels; 0 takes it out.
func SetChannel(ch int, s Source) { call("obs_set_output_source", uintptr(ch), uintptr(s)) }

// Device is what a source can open.
type Device struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Devices lists the choices of a setting of a kind of source: the cameras, the microphones, the windows.
func Devices(kind, setting string) []Device {
	props := call("obs_get_source_properties", uintptr(unsafe.Pointer(str(kind))))
	if props == 0 {
		return nil
	}
	defer call("obs_properties_destroy", props)
	p := call("obs_properties_get", props, uintptr(unsafe.Pointer(str(setting))))
	if p == 0 {
		return nil
	}
	n := call("obs_property_list_item_count", p)
	out := make([]Device, 0, n)
	for i := uintptr(0); i < n; i++ {
		d := Device{ID: text(call("obs_property_list_item_string", p, i)), Name: text(call("obs_property_list_item_name", p, i))}
		if d.ID != "" {
			out = append(out, d)
		}
	}
	return out
}

// Scene puts sources together in one picture.
type Scene uintptr

func NewScene(name string) Scene {
	return Scene(call("obs_scene_create_private", uintptr(unsafe.Pointer(str(name)))))
}

func (s Scene) Release() {
	if s != 0 {
		call("obs_scene_release", uintptr(s))
	}
}

// Source of the scene. It belongs to the scene: it is not released on its own.
func (s Scene) Source() Source { return Source(call("obs_scene_get_source", uintptr(s))) }

// Rect is a place in the picture, in pixels.
type Rect struct{ X, Y, W, H float32 }

const (
	topLeft    = 5
	stretch    = 1
	fitInside  = 2
	fitOutside = 3
)

// Item is a source in a scene.
type Item uintptr

// Add puts a source in the scene, above what is there, inside r: whole (with bars) or, with fill, covering it.
func (s Scene) Add(src Source, r Rect, fill bool) Item {
	it := call("obs_scene_add", uintptr(s), uintptr(src))
	if it == 0 {
		return 0
	}
	pos, size, how := vec2{r.X, r.Y}, vec2{r.W, r.H}, uintptr(fitInside)
	if fill {
		how = fitOutside
	}
	call("obs_sceneitem_set_alignment", it, topLeft)
	call("obs_sceneitem_set_pos", it, uintptr(unsafe.Pointer(&pos)))
	call("obs_sceneitem_set_bounds_type", it, how)
	call("obs_sceneitem_set_bounds_alignment", it, 0)
	call("obs_sceneitem_set_bounds", it, uintptr(unsafe.Pointer(&size)))
	call("obs_sceneitem_set_bounds_crop", it, flag(fill))
	return Item(it)
}

// Ways of drawing a picture that is not of the size of its place.
const (
	ScaleFast    = 0 // by the card, between the four nearest points
	ScaleBicubic = 2
	ScaleLanczos = 4
	ScaleArea    = 5
)

// SetScale says how it is drawn when its size is not that of its place.
func (i Item) SetScale(how int) { call("obs_sceneitem_set_scale_filter", uintptr(i), uintptr(how)) }

func (i Item) SetVisible(v bool) { call("obs_sceneitem_set_visible", uintptr(i), flag(v)) }
func (i Item) Remove()           { call("obs_sceneitem_remove", uintptr(i)) }

// Transition goes from one source to the next.
type Transition struct{ Source }

// NewFade makes the crossfade of the program.
func NewFade(v Video) Transition {
	t := Transition{NewSource("fade_transition", "fade", nil)}
	call("obs_transition_set_size", uintptr(t.Source), uintptr(v.Width), uintptr(v.Height))
	return t
}

// Cut shows s at once.
func (t Transition) Cut(s Source) { call("obs_transition_set", uintptr(t.Source), uintptr(s)) }

// Fade goes to s in ms milliseconds.
func (t Transition) Fade(s Source, ms int) bool {
	return yes("obs_transition_start", uintptr(t.Source), 0, uintptr(ms), uintptr(s))
}
