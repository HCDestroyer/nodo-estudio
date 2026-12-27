package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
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
	procSetHook          = user32.NewProc("SetWindowsHookExW")
	procNextHook         = user32.NewProc("CallNextHookEx")
	procUnhook           = user32.NewProc("UnhookWindowsHookEx")
	procGetClassName     = user32.NewProc("GetClassNameW")
	procSetClassLong     = user32.NewProc("SetClassLongPtrW")
	procSolidBrush       = windows.NewLazySystemDLL("gdi32.dll").NewProc("CreateSolidBrush")
	procShellExecute     = shell32.NewProc("ShellExecuteW")
	procSetExecState     = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetThreadExecutionState")
	procSetProcessInfo   = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetProcessInformation")
	procDwmSetAttribute  = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

const (
	windowTitle = "Nodo Estudio"

	mbIconInfo     = 0x40
	mbAskYesNo     = 0x04 | 0x30 | 0x100 // yes and no, a warning, «no» first
	idYes          = 6
	swRestore      = 9
	swMaximize     = 3
	swShow         = 5
	wmClose        = 0x0010
	gwlpWndProc    = ^uintptr(3) // -4
	dwmDarkTitle   = 20
	dwmBorder      = 34
	dwmCaption     = 35
	dwmText        = 36
	backColor      = 0x0f0c0b // of the page (ui/ui.css), as 0x00BBGGRR
	esContinuous   = 0x80000000
	esSystemAwake  = 0x00000001
	esDisplayAwake = 0x00000002
)

// fullSpeed asks Windows not to save power with this program. It does with those whose window is not seen or belongs to
// another one: it runs them slower and their timers late, and on air that is what must not happen.
func fullSpeed() error {
	const (
		powerThrottling = 4 // PROCESS_INFORMATION_CLASS
		speed, timers   = 1, 4
	)
	how := struct{ version, control, state uint32 }{1, speed | timers, 0}
	set := func() error {
		ok, _, err := procSetProcessInfo.Call(uintptr(windows.CurrentProcess()), powerThrottling, uintptr(unsafe.Pointer(&how)), unsafe.Sizeof(how))
		if ok == 0 {
			return err
		}
		return nil
	}
	err := set()
	if err != nil { // Windows 10 knows nothing of the timers
		how.control = speed
		err = set()
	}
	return err
}

// window opens the studio in its own window: its page, served on 127.0.0.1, in WebView2, with the monitors over it.
func window() {
	dir := home()
	again := len(os.Args) > 1 && (os.Args[1] == back || os.Args[1] == atStart)
	if len(os.Args) > 1 && os.Args[1] == atStart && !estudio.WasLive(filepath.Join(dir, "estudio.json")) {
		return // Windows started, and there is nothing to go on with
	}
	name, _ := windows.UTF16PtrFromString(`Local\NodoEstudio`)
	if _, err := windows.CreateMutex(nil, false, name); err == windows.ERROR_ALREADY_EXISTS {
		title, _ := windows.UTF16PtrFromString(windowTitle)
		for _, name := range []string{"Window Class", "webview"} { // another program's window may have the same title
			class, _ := windows.UTF16PtrFromString(name)
			if h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title))); h != 0 {
				procShowWindow.Call(h, swRestore)
				procSetForeground.Call(h)
				break
			}
		}
		return
	}
	logTo(dir)
	// With the computer busy, the program on air goes before the rest.
	if err := windows.SetPriorityClass(windows.CurrentProcess(), windows.ABOVE_NORMAL_PRIORITY_CLASS); err != nil {
		log.Printf("priority: %v", err)
	}
	if err := fullSpeed(); err != nil {
		log.Printf("full speed: %v", err)
	}
	goDark()
	nameApp()
	if file := paneFile(); file != "" {
		nativeWindow(file, dir, again)
		return
	}
	_ = os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "FF0B0C0F") // no white flash
	painted := paintFirst()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:      filepath.Join(dir, "WebView2"),
		AutoFocus:     true,
		WindowOptions: webview2.WindowOptions{Title: windowTitle, Width: 1440, Height: 960, IconId: 1, Center: true},
	})
	painted()
	if w == nil {
		noWebView()
		return
	}
	defer w.Destroy()
	w.SetSize(960, 640, webview2.HintMin)
	h := uintptr(w.Window())
	paintTitle(h)
	w.SetHtml(notePage("Abriendo el estudio", "", "", true))
	procShowWindow.Call(h, swMaximize)

	ctx, cancel := context.WithCancel(context.Background())
	r := &running{again: again}
	done := make(chan struct{})
	go func() { // the window is there from the first moment; the engine takes a few seconds
		defer close(done)
		r.start(ctx, w, h, dir)
	}()
	r.askToClose(h)
	w.Run()
	cancel()
	procShowWindow.Call(h, 0)
	<-done
	r.close()
	r.g.leave()
}

// running is the studio once the engine is open.
type running struct {
	mu  sync.Mutex
	s   *estudio.Studio
	d   *desk
	v   *estudio.Server
	srv *http.Server
	g   *guardian
	// again: it was opened to go on with what was cut.
	again bool
}

func (r *running) start(ctx context.Context, w webview2.WebView, h uintptr, dir string) {
	fail := func(text string, err error) {
		log.Printf("start: %v", err)
		w.Dispatch(func() { w.SetHtml(notePage("Nodo Estudio no pudo empezar", text, err.Error(), false)) })
	}
	s, err := open(dir)
	if err != nil {
		fail("Actualiza el controlador de la tarjeta de video y reinicia la computadora. Si sigue igual, instala Nodo Estudio otra vez.", err)
		return
	}
	r.mu.Lock()
	r.s = s
	r.mu.Unlock()
	r.g = watched(ctx, s)
	if r.again {
		go func() { _ = s.ComeBack() }()
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fail("No hay un puerto libre en esta computadora.", err)
		return
	}
	made := make(chan struct{})
	d := newDesk(w.Dispatch, func() { w.Dispatch(w.Terminate) }, s)
	go func() {
		d.enter(h)
		close(made)
	}()
	select {
	case <-made:
	case <-ctx.Done(): // closed while it was opening
		ln.Close()
		return
	}
	v := estudio.NewServer(s, web.UI(), d)
	srv := newServer(v)
	r.mu.Lock()
	r.d, r.v, r.srv = d, v, srv
	r.mu.Unlock()
	go func() { _ = srv.Serve(ln) }()
	go keepAwake(ctx, s.Live)
	page := v.Enter(ln.Addr().String())
	if tellPage != "" {
		_ = os.WriteFile(filepath.Join(dir, tellPage), []byte(page), 0o600)
	}
	w.Dispatch(func() { w.Navigate(page) })
	go watchPage(ctx, w, v, page)
}

func (r *running) close() {
	if r.srv != nil {
		r.srv.Close()
		r.v.Close()
	}
	if r.s != nil {
		r.s.Close()
		r.s.End()
	}
}

// watchPage opens the page again when it goes away: it is another program of Windows and may die; the air does not depend
// on it.
func watchPage(ctx context.Context, w webview2.WebView, v *estudio.Server, page string) {
	began := time.Now()
	most := 20
	for gone, tried := -20, false; ctx.Err() == nil; time.Sleep(time.Second) { // the first time ever takes longer
		if gone++; v.Watched() {
			if gone < 0 {
				log.Printf("page ready in %.1f s", time.Since(began).Seconds())
			}
			gone, tried, most = 0, false, 3
		}
		if gone < most {
			continue
		}
		if gone = 0; !tried {
			log.Print("the page went away: opening it again")
			w.Dispatch(func() { w.Navigate(page) })
			tried, most = true, 15 // a slow computer takes its time; the browser is the last thing to try
			continue
		}
		log.Print("the window lost its page: opening it in the browser")
		v.Loose()
		shell(page)
		return
	}
}

// paintFirst gives the next window of this thread its colours before it is seen: it would be white until its page comes.
func paintFirst() (stop func()) {
	const wmCBT, createWnd, activate, classBrush = 5, 3, 5, ^uintptr(9) // WH_CBT, HCBT_CREATEWND, HCBT_ACTIVATE, GCLP_HBRBACKGROUND
	var hook, ours uintptr
	hook, _, _ = procSetHook.Call(wmCBT, windows.NewCallback(func(code, h, l uintptr) uintptr {
		if code == activate && h == ours {
			paintTitle(h) // too early for Windows before
		}
		if code == createWnd && ours == 0 {
			class := make([]uint16, 16)
			n, _, _ := procGetClassName.Call(h, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
			if windows.UTF16ToString(class[:n]) == "webview" {
				ours = h
				brush, _, _ := procSolidBrush.Call(backColor)
				procSetClassLong.Call(h, classBrush, brush)
			}
		}
		r, _, _ := procNextHook.Call(hook, code, h, l)
		return r
	}), 0, uintptr(windows.GetCurrentThreadId()))
	return func() { procUnhook.Call(hook) }
}

// paintTitle gives the title bar the colour of the page (Windows 11; before, just dark).
func paintTitle(h uintptr) {
	for attr, v := range map[uintptr]uint32{dwmDarkTitle: 1, dwmBorder: 0x372f2b, dwmCaption: backColor, dwmText: 0xf6f4f3} {
		procDwmSetAttribute.Call(h, attr, uintptr(unsafe.Pointer(&v)), 4)
	}
}

// askToClose asks before a click on the X cuts a stream: the page does it, or Windows if there is no page.
func (r *running) askToClose(h uintptr) {
	var old uintptr
	old, _, _ = procSetWindowLongPtr.Call(h, gwlpWndProc, windows.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		if msg == wmClose && !r.mayClose(h) {
			return 0
		}
		x, _, _ := procCallWindowProc.Call(old, h, msg, wp, lp)
		return x
	}))
}

func (r *running) mayClose(h uintptr) bool {
	r.mu.Lock()
	s, d, v := r.s, r.d, r.v
	r.mu.Unlock()
	if s == nil || !s.Live() || d != nil && d.sure.Load() {
		return true
	}
	if v != nil && v.Watched() {
		procShowWindow.Call(h, swShow)
		procSetForeground.Call(h)
		s.AskClose(true)
		return false
	}
	return messageBox(h, "Estás al aire o grabando. Si cierras Nodo Estudio se corta.\n\n¿Cerrar de todos modos?", mbAskYesNo) == idYes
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
