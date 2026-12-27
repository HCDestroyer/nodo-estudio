package mixer

import (
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The sound of the mixer in Blackmagic's component. As for the picture, the numbers are places in its tables.
var (
	iidSound        = windows.GUID{Data1: 0xF112342E, Data2: 0xB867, Data3: 0x4BF9, Data4: [8]byte{0xB2, 0xE0, 0xB3, 0x22, 0x5E, 0x38, 0x25, 0x52}}
	iidSoundInputs  = windows.GUID{Data1: 0x019DABB8, Data2: 0xEF1A, Data3: 0x4BB6, Data4: [8]byte{0x94, 0x60, 0x69, 0x72, 0xC5, 0xAD, 0x2B, 0x07}}
	iidSoundSources = windows.GUID{Data1: 0x97504C44, Data2: 0xD0E6, Data3: 0x40D8, Data4: [8]byte{0x86, 0x49, 0x7C, 0x7F, 0xC1, 0xAF, 0xC1, 0x58}}
)

const (
	soundInputs = 16 // of the sound of the mixer

	soundType    = 3 // of an input
	soundID      = 8
	soundSources = 9

	getFader  = 17 // of a source
	setFader  = 18
	getCanMix = 19
	getMix    = 20
	setMix    = 21

	typeMic = 0x6164696E // 'adin'
)

// ears are the sounds of the mixer, open.
type ears struct {
	all []source
	at  []*object
}

func openSounds(sw *object) *ears {
	e := &ears{}
	var desk *object
	if sw.call(0, uintptr(unsafe.Pointer(&iidSound)), uintptr(unsafe.Pointer(&desk))) != 0 || desk == nil {
		return e // an old one, with another kind of sound
	}
	defer desk.call(release)
	desk.eachAt(soundInputs, &iidSoundInputs, func(in *object) bool {
		defer in.call(release)
		var id int64
		var kind uint32
		in.call(soundID, uintptr(unsafe.Pointer(&id)))
		in.call(soundType, uintptr(unsafe.Pointer(&kind)))
		in.eachAt(soundSources, &iidSoundSources, func(src *object) bool {
			e.all, e.at = append(e.all, source{input: int(id), mic: kind == typeMic}), append(e.at, src)
			return true
		})
		return true
	})
	return e
}

func (e *ears) close() {
	for _, o := range e.at {
		o.call(release)
	}
	e.all, e.at = nil, nil
}

func (e *ears) look() []source {
	for i, o := range e.at {
		var how, can uint32
		var db float64
		o.call(getMix, uintptr(unsafe.Pointer(&how)))
		o.call(getCanMix, uintptr(unsafe.Pointer(&can)))
		o.call(getFader, uintptr(unsafe.Pointer(&db)))
		e.all[i].how, e.all[i].can, e.all[i].db = byte(how), byte(can), db
	}
	return e.all
}

func (e *ears) order(o Order) {
	for i, x := range e.at {
		if e.all[i].input != o.Input {
			continue
		}
		if o.Do == Volume {
			x.call(setFader, uintptr(math.Float64bits(fader(o.DB)))) // the first arguments go in both kinds of register
		} else if how, ok := howOf(o.How); ok {
			x.call(setMix, uintptr(how))
		}
	}
}
