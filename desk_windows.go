package main

import (
	"os"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"

	"nodo/estudio/estudio"
)

var (
	procRegisterClassEx = user32.NewProc("RegisterClassExW")
	procCreateWindowEx  = user32.NewProc("CreateWindowExW")
	procDefWindowProc   = user32.NewProc("DefWindowProcW")
	procSetWindowPos    = user32.NewProc("SetWindowPos")
	procDestroyWindow   = user32.NewProc("DestroyWindow")
	ole32               = windows.NewLazySystemDLL("ole32.dll")
	procOleInitialize   = ole32.NewProc("OleInitialize")
	procOleUninitialize = ole32.NewProc("OleUninitialize")
	procTaskMemFree     = ole32.NewProc("CoTaskMemFree")
	procSetWindowRgn    = user32.NewProc("SetWindowRgn")
	gdi32               = windows.NewLazySystemDLL("gdi32.dll")
	procCreateRectRgn   = gdi32.NewProc("CreateRectRgn")
	procCombineRgn      = gdi32.NewProc("CombineRgn")
	procDeleteObject    = gdi32.NewProc("DeleteObject")
)

const (
	wsChild        = 0x40000000
	wsClipSiblings = 0x04000000
	wsDisabled     = 0x08000000
	wmEraseBkgnd   = 0x0014
	swpNoActivate  = 0x0010
	swpShow        = 0x0040
	swpHide        = 0x0080
	swpNoMove      = 0x0002
	swpNoSize      = 0x0001
	rgnDiff        = 4
)

// desk is what the window does for the page. The monitors are windows of their own inside this one, over the page: the
// engine draws in them with the graphics card.
type desk struct {
	on   func(func()) // runs something on the thread of the monitors
	quit func()
	hwnd uintptr
	s    *estudio.Studio

	mu   sync.Mutex
	mons map[string]uintptr
	last map[string]estudio.Spot
	off  bool
	sure atomic.Bool // the person already said yes to closing
}

// newDesk is a desk without a window yet. on runs things on the thread that will have the monitors, and quit closes the window.
func newDesk(on func(func()), quit func(), s *estudio.Studio) *desk {
	return &desk{on: on, quit: quit, s: s, off: true}
}

var monitorClass = sync.OnceValue(func() *uint16 {
	class, _ := windows.UTF16PtrFromString("NodoEstudioMonitor")
	type wndClass struct {
		size, style                   uint32
		proc                          uintptr
		extraC, extraW                int32
		instance, icon, cursor, brush uintptr
		menu, name                    *uint16
		small                         uintptr
	}
	c := wndClass{name: class, proc: windows.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		if msg == wmEraseBkgnd { // the engine paints it whole
			return 1
		}
		r, _, _ := procDefWindowProc.Call(h, msg, wp, lp)
		return r
	})}
	c.size = uint32(unsafe.Sizeof(c))
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&c)))
	return class
})

// enter puts the monitors, still hidden, in a window. The mouse does not see them: what is done over them is for the window.
func (d *desk) enter(hwnd uintptr) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.hwnd, d.mons, d.last = hwnd, map[string]uintptr{}, map[string]estudio.Spot{}
	d.run(func() {
		for _, name := range []string{"preview", "program"} {
			d.mons[name], _, _ = procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(monitorClass())), 0, wsChild|wsClipSiblings|wsDisabled, 0, 0, 16, 9, hwnd, 0, 0, 0)
		}
	})
	d.off = false
}

// leave takes them away: the window goes, or is gone already.
func (d *desk) leave() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.off = true
	for name := range d.last {
		d.s.CloseMonitor(name)
	}
	d.run(func() {
		for _, h := range d.mons {
			procDestroyWindow.Call(h)
		}
	})
	d.hwnd, d.mons, d.last = 0, nil, nil
}

// run does something on the thread of the monitors and waits for it.
func (d *desk) run(f func()) {
	done := make(chan struct{})
	d.on(func() {
		defer close(done)
		f()
	})
	<-done
}

// Place puts the monitors where the page says and hides the ones it leaves out.
func (d *desk) Place(spots map[string]estudio.Spot) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.off {
		return
	}
	d.run(func() { // windows are moved from their own thread
		for name, h := range d.mons {
			if p, ok := spots[name]; ok && p.W > 0 && p.H > 0 {
				cutOut(h, p, d.last[name])
				procSetWindowPos.Call(h, 0, uintptr(p.X), uintptr(p.Y), uintptr(p.W), uintptr(p.H), swpNoActivate|swpShow)
			} else {
				procSetWindowPos.Call(h, 0, 0, 0, 0, 0, swpNoActivate|swpHide|swpNoMove|swpNoSize)
			}
		}
	})
	for name, h := range d.mons {
		p, on := spots[name]
		was, known := d.last[name]
		if on && !known {
			d.s.Monitor(name, h, p.W, p.H)
		}
		if on || known {
			if d.last[name] = p; p.W != was.W || p.H != was.H {
				d.s.SizeMonitor(name, p.W, p.H, on)
			}
		}
	}
}

// cutOut leaves in a monitor the holes of what is over it: a menu is seen and the picture around it goes on.
func cutOut(h uintptr, p, was estudio.Spot) {
	if len(p.Holes) == 0 {
		if len(was.Holes) > 0 {
			procSetWindowRgn.Call(h, 0, 1)
		}
		return
	}
	all, _, _ := procCreateRectRgn.Call(0, 0, uintptr(p.W), uintptr(p.H))
	for _, o := range p.Holes {
		x, _, _ := procCreateRectRgn.Call(uintptr(o.X), uintptr(o.Y), uintptr(o.X+o.W), uintptr(o.Y+o.H))
		procCombineRgn.Call(all, all, x, rgnDiff)
		procDeleteObject.Call(x)
	}
	if ok, _, _ := procSetWindowRgn.Call(h, all, 1); ok == 0 { // it is Windows' now, unless it did not want it
		procDeleteObject.Call(all)
	}
}

func (d *desk) Open(path string) {
	_ = os.MkdirAll(path, 0o755)
	shell(path)
}

// Quit closes the window, with nothing more to ask.
func (d *desk) Quit() {
	d.sure.Store(true)
	d.quit()
}
