package main

import (
	"os"
	"runtime"
	"sync"
	"unicode/utf16"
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
	procGetOpenFileName = windows.NewLazySystemDLL("comdlg32.dll").NewProc("GetOpenFileNameW")
	shell32             = windows.NewLazySystemDLL("shell32.dll")
	procBrowseFolder    = shell32.NewProc("SHBrowseForFolderW")
	procPathFromIDList  = shell32.NewProc("SHGetPathFromIDListW")
	ole32               = windows.NewLazySystemDLL("ole32.dll")
	procOleInitialize   = ole32.NewProc("OleInitialize")
	procOleUninitialize = ole32.NewProc("OleUninitialize")
	procTaskMemFree     = ole32.NewProc("CoTaskMemFree")
)

const (
	wsChild         = 0x40000000
	wsClipSiblings  = 0x04000000
	wmEraseBkgnd    = 0x0014
	swpNoActivate   = 0x0010
	swpShow         = 0x0040
	swpHide         = 0x0080
	swpNoMove       = 0x0002
	swpNoSize       = 0x0001
	ofnFileMustOpen = 0x1000 | 0x800 | 0x4 | 0x8 // the file and its folder exist, no «read only», the folder stays
	bifNewStyle     = 0x0040 | 0x0001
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

// PickFile opens Windows' own dialog. It is run on a thread of its own, so the program goes on meanwhile.
func (d *desk) PickFile(kind string) string {
	got := make(chan string)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		procOleInitialize.Call(0)
		defer procOleUninitialize.Call()
		if kind == "folder" {
			got <- d.pickFolder()
		} else {
			got <- d.pickFile(kind)
		}
	}()
	return <-got
}

func (d *desk) pickFile(kind string) string {
	filter := "Imágenes\x00*.png;*.jpg;*.jpeg;*.gif;*.bmp;*.webp\x00Todos\x00*.*\x00\x00"
	title := "Elegir imagen"
	if kind == "video" {
		filter, title = "Videos\x00*.mp4;*.mov;*.mkv;*.webm;*.avi;*.ts;*.m4v;*.mp3;*.wav;*.m4a\x00Todos\x00*.*\x00\x00", "Elegir video"
	}
	type openFile struct {
		size               uint32
		owner, instance    uintptr
		filter, custom     *uint16
		maxCustom, index   uint32
		file               *uint16
		maxFile            uint32
		fileTitle          *uint16
		maxTitle           uint32
		dir, title         *uint16
		flags              uint32
		offset, ext        uint16
		defExt             *uint16
		custData, hook     uintptr
		template           *uint16
		reserved           uintptr
		reserved2, flagsEx uint32
	}
	path := make([]uint16, 4096)
	utf := utf16.Encode([]rune(filter)) // with its zeros inside
	t, _ := windows.UTF16PtrFromString(title)
	o := openFile{owner: d.hwnd, filter: &utf[0], index: 1, file: &path[0], maxFile: uint32(len(path)), title: t, flags: ofnFileMustOpen}
	o.size = uint32(unsafe.Sizeof(o))
	if ok, _, _ := procGetOpenFileName.Call(uintptr(unsafe.Pointer(&o))); ok == 0 {
		return ""
	}
	return windows.UTF16ToString(path)
}

func (d *desk) pickFolder() string {
	type browse struct {
		owner, root uintptr
		name, title *uint16
		flags       uint32
		fn, param   uintptr
		image       int32
	}
	name := make([]uint16, windows.MAX_PATH)
	t, _ := windows.UTF16PtrFromString("Carpeta de las grabaciones")
	b := browse{owner: d.hwnd, name: &name[0], title: t, flags: bifNewStyle}
	id, _, _ := procBrowseFolder.Call(uintptr(unsafe.Pointer(&b)))
	if id == 0 {
		return ""
	}
	defer procTaskMemFree.Call(id)
	path := make([]uint16, 4096)
	procPathFromIDList.Call(id, uintptr(unsafe.Pointer(&path[0])))
	return windows.UTF16ToString(path)
}
