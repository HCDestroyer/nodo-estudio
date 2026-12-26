package motor

import (
	"math"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// meters keeps the last level of every source that is being measured.
type meters struct {
	mu   sync.Mutex
	next uintptr
	peak map[uintptr]float32 // dB
	cb   uintptr
}

// Meter measures the sound of a source.
type Meter struct {
	e  *Engine
	id uintptr
	vm uintptr
}

const silent = -100

// NewMeter starts measuring s, after its volume.
func (e *Engine) NewMeter(s Source) *Meter {
	m := &e.meters
	m.mu.Lock()
	if m.cb == 0 {
		m.peak = map[uintptr]float32{}
		m.cb = windows.NewCallback(func(id, _, peak, _ uintptr) uintptr {
			p := *(**[2]float32)(unsafe.Pointer(&peak))
			v := max(p[0], p[1])
			if math.IsInf(float64(v), 0) || math.IsNaN(float64(v)) || v < silent {
				v = silent
			}
			m.mu.Lock()
			if v > m.peak[id] {
				m.peak[id] = v
			}
			m.mu.Unlock()
			return 0
		})
	}
	m.next++
	id := m.next
	m.peak[id] = silent
	m.mu.Unlock()
	vm := call("obs_volmeter_create", 2)
	call("obs_volmeter_add_callback", vm, m.cb, id)
	call("obs_volmeter_attach_source", vm, uintptr(s))
	return &Meter{e: e, id: id, vm: vm}
}

// Peak is the loudest since the last time it was asked, in dB. Any thread.
func (m *Meter) Peak() float32 {
	m.e.meters.mu.Lock()
	defer m.e.meters.mu.Unlock()
	v := m.e.meters.peak[m.id]
	m.e.meters.peak[m.id] = silent
	return v
}

func (m *Meter) Close() {
	call("obs_volmeter_remove_callback", m.vm, m.e.meters.cb, m.id)
	call("obs_volmeter_destroy", m.vm)
	m.e.meters.mu.Lock()
	delete(m.e.meters.peak, m.id)
	m.e.meters.mu.Unlock()
}
