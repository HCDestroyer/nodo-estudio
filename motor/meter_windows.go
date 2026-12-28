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
	came map[uintptr]int     // times that sound came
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
		m.peak, m.came = map[uintptr]float32{}, map[uintptr]int{}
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
			m.came[id]++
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

// Came is how many times sound came, silence included: a source that gives nothing at all stays in the same number. Any thread.
func (m *Meter) Came() int {
	m.e.meters.mu.Lock()
	defer m.e.meters.mu.Unlock()
	return m.e.meters.came[m.id]
}

func (m *Meter) Close() {
	call("obs_volmeter_remove_callback", m.vm, m.e.meters.cb, m.id)
	call("obs_volmeter_destroy", m.vm)
	m.e.meters.mu.Lock()
	delete(m.e.meters.peak, m.id)
	delete(m.e.meters.came, m.id)
	m.e.meters.mu.Unlock()
}
