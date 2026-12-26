package main

import (
	"context"
	"log"
	"net"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"

	"nodo/estudio/estudio"
	"nodo/estudio/web"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procMessageBoxW      = user32.NewProc("MessageBoxW")
	procFindWindowW      = user32.NewProc("FindWindowW")
	procShowWindow       = user32.NewProc("ShowWindow")
	procSetForeground    = user32.NewProc("SetForegroundWindow")
	procSetWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProc   = user32.NewProc("CallWindowProcW")
	procShellExecute     = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteW")
	procSetExecState     = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetThreadExecutionState")
	procDwmSetAttribute  = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

const (
	windowTitle = "Nodo Estudio"

	mbIconError    = 0x10
	mbIconInfo     = 0x40
	mbAskYesNo     = 0x04 | 0x30 | 0x100 // yes and no, a warning, «no» first
	idYes          = 6
	swRestore      = 9
	swMaximize     = 3
	wmClose        = 0x0010
	gwlpWndProc    = ^uintptr(3) // -4
	dwmDarkTitle   = 20
	esContinuous   = 0x80000000
	esSystemAwake  = 0x00000001
	esDisplayAwake = 0x00000002
)

// window opens the studio in its own window: its page, served on 127.0.0.1, in WebView2, with the monitors over it.
func window() {
	name, _ := windows.UTF16PtrFromString(`Local\NodoEstudio`)
	if _, err := windows.CreateMutex(nil, false, name); err == windows.ERROR_ALREADY_EXISTS {
		title, _ := windows.UTF16PtrFromString(windowTitle)
		class, _ := windows.UTF16PtrFromString("webview") // another program's window may have the same title
		if h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title))); h != 0 {
			procShowWindow.Call(h, swRestore)
			procSetForeground.Call(h)
		}
		return
	}
	dir := home()
	logTo(dir)
	// With the computer busy, the program on air goes before the rest.
	if err := windows.SetPriorityClass(windows.CurrentProcess(), windows.ABOVE_NORMAL_PRIORITY_CLASS); err != nil {
		log.Printf("priority: %v", err)
	}
	s, err := open(dir)
	if err != nil {
		log.Printf("start: %v", err)
		messageBox(0, "Nodo Estudio no pudo abrir el motor de video.\n\nActualiza el controlador de la tarjeta de video y reinicia la computadora. Si sigue igual, instala Nodo Estudio otra vez.\n\nDetalle: "+err.Error(), mbIconError)
		return
	}
	defer s.Close()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		messageBox(0, "Nodo Estudio no encontró un puerto libre en este equipo: "+err.Error(), mbIconError)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go keepAwake(ctx, s.Live)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:      filepath.Join(dir, "WebView2"),
		AutoFocus:     true,
		WindowOptions: webview2.WindowOptions{Title: windowTitle, Width: 1440, Height: 960, IconId: 1, Center: true},
	})
	if w == nil {
		noWebView()
		return
	}
	defer w.Destroy()
	w.SetSize(960, 640, webview2.HintMin)
	h := uintptr(w.Window())
	dark := int32(1)
	procDwmSetAttribute.Call(h, dwmDarkTitle, uintptr(unsafe.Pointer(&dark)), 4)
	askToClose(h, s.Live)
	procShowWindow.Call(h, swMaximize)
	d := newDesk(w, h, s)
	v := estudio.NewServer(s, web.UI(), d)
	defer v.Close()
	srv := newServer(v)
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()
	page := v.Enter(ln.Addr().String())
	w.Navigate(page)
	go func() { // the page is another program of Windows and may die; the air does not depend on it
		began := time.Now()
		for gone, tried := -30, false; ctx.Err() == nil; time.Sleep(time.Second) { // the first time ever takes longer
			if gone++; v.Watched() {
				if gone < 0 {
					log.Printf("page ready in %.1f s", time.Since(began).Seconds())
				}
				gone, tried = 0, false
			}
			if gone < 8 {
				continue
			}
			if gone = 0; !tried {
				log.Print("the page went away: opening it again")
				w.Dispatch(func() { w.Navigate(page) })
				tried = true
				continue
			}
			log.Print("the window lost its page: opening it in the browser")
			v.Loose()
			shell(page)
			return
		}
	}()
	w.Run()
	cancel()
	d.close()
}

// askToClose asks before a click on the X cuts a stream.
func askToClose(h uintptr, live func() bool) {
	var old uintptr
	old, _, _ = procSetWindowLongPtr.Call(h, gwlpWndProc, windows.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		if msg == wmClose && live() &&
			messageBox(h, "Estás al aire o grabando. Si cierras Nodo Estudio se corta.\n\n¿Cerrar de todos modos?", mbAskYesNo) != idYes {
			return 0
		}
		r, _, _ := procCallWindowProc.Call(old, h, msg, wp, lp)
		return r
	}))
}

func messageBox(owner uintptr, text string, kind uintptr) uintptr {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString(windowTitle)
	r, _, _ := procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), kind)
	return r
}

// noWebView: Windows 10 without Microsoft Edge WebView2 (Windows 11 always has it). The download page opens.
func noWebView() {
	messageBox(0, "Nodo Estudio necesita el componente Microsoft Edge WebView2, que Windows 11 ya trae.\n\n"+
		"Se abrirá la página de Microsoft para instalarlo; después abre Nodo Estudio otra vez.", mbIconInfo)
	shell("https://developer.microsoft.com/microsoft-edge/webview2/")
}

func shell(what string) {
	op, _ := windows.UTF16PtrFromString("open")
	u, _ := windows.UTF16PtrFromString(what)
	procShellExecute.Call(0, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(u)), 0, 0, 1)
}

// keepAwake keeps the computer and its screen from sleeping while it is on air or recording.
func keepAwake(ctx context.Context, live func() bool) {
	runtime.LockOSThread() // Windows keeps the request per thread
	defer runtime.UnlockOSThread()
	defer procSetExecState.Call(esContinuous)
	was := false
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if on := live(); on != was {
			was = on
			state := uintptr(esContinuous)
			if on {
				state |= esSystemAwake | esDisplayAwake
			}
			procSetExecState.Call(state)
		}
	}
}
