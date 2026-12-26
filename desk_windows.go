package main

import (
	"os"
	"sync"
	"sync/atomic"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"

	"nodo/estudio/estudio"
)

var (
	procRegisterClassEx = user32.NewProc("RegisterClassExW")
	procCreateWindowEx  = user32.NewProc("CreateWindowExW")
	procDefWindowProc   = user32.NewProc("DefWindowProcW")
	procSetWindowPos    = user32.NewProc("SetWindowPos")
	ole32               = windows.NewLazySystemDLL("ole32.dll")
	procOleInitialize   = ole32.NewProc("OleInitialize")
	procOleUninitialize = ole32.NewProc("OleUninitialize")
	procTaskMemFree     = ole32.NewProc("CoTaskMemFree")
)

const (
	wsChild        = 0x40000000
	wsClipSiblings = 0x04000000
	wmEraseBkgnd   = 0x0014
	swpNoActivate  = 0x0010
	swpShow        = 0x0040
	swpHide        = 0x0080
	swpNoMove      = 0x0002
	swpNoSize      = 0x0001
)

// desk is what the window does for the page. The monitors are windows of their own inside this one, over the page: the
// engine draws in them with the graphics card.
type desk struct {
	w    webview2.WebView
	hwnd uintptr
	s    *estudio.Studio

	mu   sync.Mutex
	mons map[string]uintptr
	last map[string]estudio.Spot
	off  bool
	sure atomic.Bool // the person already said yes to closing
}

func newDesk(w webview2.WebView, hwnd uintptr, s *estudio.Studio) *desk {
	d := &desk{w: w, hwnd: hwnd, s: s, mons: map[string]uintptr{}, last: map[string]estudio.Spot{}}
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
	for _, name := range []string{"preview", "program"} {
		d.mons[name], _, _ = procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), 0, wsChild|wsClipSiblings, 0, 0, 16, 9, hwnd, 0, 0, 0)
	}
	return d
}

// Place puts the monitors where the page says and hides the ones it leaves out.
func (d *desk) Place(spots map[string]estudio.Spot) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.off {
		return
	}
	moved := make(chan struct{})
	d.w.Dispatch(func() { // windows are moved from their own thread
		defer close(moved)
		for name, h := range d.mons {
			if p, ok := spots[name]; ok && p.W > 0 && p.H > 0 {
				procSetWindowPos.Call(h, 0, uintptr(p.X), uintptr(p.Y), uintptr(p.W), uintptr(p.H), swpNoActivate|swpShow)
			} else {
				procSetWindowPos.Call(h, 0, 0, 0, 0, 0, swpNoActivate|swpHide|swpNoMove|swpNoSize)
			}
		}
	})
	<-moved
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

// close is run on the window's thread once it is gone: nobody would answer to Place any more.
func (d *desk) close() {
	go func() { // one may be waiting for the thread
		d.mu.Lock()
		d.off = true
		d.mu.Unlock()
	}()
}

func (d *desk) Open(path string) {
	_ = os.MkdirAll(path, 0o755)
	shell(path)
}

// Quit closes the window, with nothing more to ask.
func (d *desk) Quit() {
	d.sure.Store(true)
	d.w.Dispatch(d.w.Terminate)
}
