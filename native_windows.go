package main

import (
	"bufio"
	"context"
	"encoding/json"
	"image"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"nodo/estudio/estudio"
	"nodo/estudio/motor"
	"nodo/estudio/web"
)

// The window is a program of its own (ventana/, in Rust), that draws what this one tells it and asks it for things, one line
// of JSON each: if it falls, the air goes on and it is opened again. The small pictures go by shared memory.

const (
	paneExe   = "nodo-estudio-ventana.exe"
	paneFalls = 3 // so many in a row, and the page is opened in the browser
	paneLasts = time.Minute
)

// paneFile is the window's program, or "" when it is not there or the page was asked for.
func paneFile() string {
	exe, err := os.Executable()
	if err != nil || os.Getenv("NODO_ESTUDIO_PAGINA") != "" {
		return ""
	}
	f := filepath.Join(filepath.Dir(exe), paneExe)
	if _, err := os.Stat(f); err != nil {
		return ""
	}
	return f
}

// said is a line of the window.
type said struct {
	Ask   uint64 `json:"ask"` // the number of what is asked for, that comes back with the answer
	Do    string `json:"do"`
	Hello uint64 `json:"hello"` // its window
	Look  *bool  `json:"look"`  // whether the small pictures are seen
	Bye   bool   `json:"bye"`   // the person closed it
}

// pane is one run of the window.
type pane struct {
	in    io.WriteCloser
	mu    sync.Mutex // of in
	look  atomic.Bool
	hello chan uintptr
	bye   atomic.Bool
	done  chan struct{} // it ended
	ask   func([]byte) (any, error)
}

func openPane(file string, ask func([]byte) (any, error)) (*pane, error) {
	c := exec.Command(file, version)
	c.Stderr = log.Writer()
	in, err := c.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := c.StdoutPipe()
	if err != nil {
		return nil, err
	}
	c.SysProcAttr = &syscall.SysProcAttr{}
	if err := c.Start(); err != nil {
		return nil, err
	}
	p := &pane{in: in, hello: make(chan uintptr, 1), done: make(chan struct{}), ask: ask}
	p.look.Store(true)
	go func() {
		defer close(p.done)
		p.listen(out)
		_ = in.Close()
		if err := c.Wait(); err != nil {
			log.Printf("window: %v", err)
		}
	}()
	return p, nil
}

func (p *pane) listen(out io.Reader) {
	lines := bufio.NewReaderSize(out, 1<<16)
	for {
		b, err := lines.ReadBytes('\n')
		if err != nil {
			return
		}
		var q said
		if json.Unmarshal(b, &q) != nil {
			continue
		}
		switch {
		case q.Hello != 0:
			p.hello <- uintptr(q.Hello)
		case q.Look != nil:
			p.look.Store(*q.Look)
		case q.Bye:
			p.bye.Store(true)
		case q.Do == "go" || q.Do == "prepare" || q.Do == "monitors": // in their order
			p.answer(q.Ask, b)
		default:
			go p.answer(q.Ask, b)
		}
	}
}

func (p *pane) answer(n uint64, b []byte) {
	v, err := p.ask(b)
	m := map[string]any{"ask": n}
	if err != nil {
		m["error"] = err.Error()
	} else {
		m["ok"] = v
	}
	p.tell(m)
}

// tell writes a line; false when nobody reads any more.
func (p *pane) tell(v any) bool {
	b, err := json.Marshal(v)
	if err != nil {
		log.Printf("window: %v", err)
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err = p.in.Write(append(b, '\n'))
	return err == nil
}

// sheets is the memory that both programs see. It starts with a count, odd while it is being written, and the height.
type sheets struct {
	name string
	mem  []byte
}

const sheetHead = 64

func newSheets(w, h int) *sheets {
	size := sheetHead + w*h*4
	name := `Local\NodoEstudio-` + estudio.Word()
	n, _ := windows.UTF16PtrFromString(name)
	m, err := windows.CreateFileMapping(windows.InvalidHandle, nil, windows.PAGE_READWRITE, 0, uint32(size), n)
	if m == 0 {
		log.Printf("shared memory: %v", err)
		return &sheets{}
	}
	at, err := windows.MapViewOfFile(m, windows.FILE_MAP_WRITE, 0, 0, uintptr(size))
	if at == 0 {
		log.Printf("shared memory: %v", err)
		return &sheets{}
	}
	return &sheets{name: name, mem: unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&at))), size)}
}

func (s *sheets) put(m *image.RGBA) uint32 {
	if s.mem == nil {
		return 0
	}
	count := (*atomic.Uint32)(unsafe.Pointer(&s.mem[0]))
	count.Add(1)
	*(*uint32)(unsafe.Pointer(&s.mem[4])) = uint32(m.Rect.Dy())
	copy(s.mem[sheetHead:], m.Pix)
	return count.Add(1)
}

// nativeWindow opens the studio in the program of the window. It comes back when the person closes it.
func nativeWindow(file, dir string, again bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	n := &native{ctx: ctx, file: file, ready: make(chan struct{}), quit: make(chan struct{}), sheets: newSheets(motor.CellW*motor.SheetCols, motor.CellH*motor.SheetRows), large: newSheets(estudio.DrawnW, estudio.DrawnH), hand: newHand()}
	started := make(chan struct{})
	go func() { // the window is there from the first moment; the engine takes a few seconds
		defer close(started)
		n.start(dir, again)
	}()
	n.run()
	cancel()
	<-started
	n.close()
}

type native struct {
	ctx    context.Context
	file   string
	sheets *sheets
	large  *sheets // what the window asked to see drawn
	hand   *hand
	ready  chan struct{} // the engine is open, or it could not
	fail   map[string]string
	quit   chan struct{}
	once   sync.Once

	s    *estudio.Studio
	v    *estudio.Server
	d    *desk
	g    *guardian
	page string
	end  func()
	calm chan struct{} // closed when what was closed for the air is open again
}

func (n *native) start(dir string, again bool) {
	defer close(n.ready)
	s, err := open(dir)
	if err != nil {
		log.Printf("start: %v", err)
		n.fail = map[string]string{"text": "Actualiza el controlador de la tarjeta de video y reinicia la computadora. Si sigue igual, instala Nodo Estudio otra vez.", "detail": err.Error()}
		return
	}
	n.s = s
	n.g = watched(n.ctx, s)
	if again {
		go func() { _ = s.ComeBack() }()
	}
	n.d = newDesk(n.hand.Dispatch, func() { n.once.Do(func() { close(n.quit) }) }, s)
	n.v = estudio.NewServer(s, web.UI(), n.d)
	ln, err := net.Listen("tcp", "127.0.0.1:0") // for the screen of the prompter, and for a browser if the window cannot be
	if err == nil {
		srv := newServer(n.v)
		n.page = n.v.Enter(ln.Addr().String())
		n.end = func() { srv.Close() }
		go func() { _ = srv.Serve(ln) }()
	} else {
		log.Printf("page: %v", err)
	}
	if tellPage != "" {
		_ = os.WriteFile(filepath.Join(dir, tellPage), []byte(n.page), 0o600)
	}
	go keepAwake(n.ctx, s.Live)
	n.calm = calmDrive(n.ctx, s, dir)
}

func (n *native) close() {
	if n.end != nil {
		n.end()
	}
	if n.v != nil {
		n.v.Close()
	}
	if n.s != nil {
		n.s.Close()
		n.s.End()
	}
	if n.calm != nil {
		<-n.calm
	}
	n.g.leave()
}

func (n *native) ask(b []byte) (any, error) {
	select {
	case <-n.ready:
	case <-n.ctx.Done():
	}
	if n.v == nil {
		return nil, context.Canceled
	}
	var q said
	if _ = json.Unmarshal(b, &q); q.Do == "openPrompter" {
		if n.page != "" {
			shell(n.page + "#apuntador")
		}
		return nil, nil
	}
	return n.v.Answer(b)
}

// run keeps the window open until the person closes it.
func (n *native) run() {
	falls := 0
	for {
		began := time.Now()
		p, err := openPane(n.file, n.ask)
		if err != nil {
			log.Printf("window: %v", err)
		} else if n.attend(p) {
			return
		}
		if time.Since(began) > paneLasts {
			falls = 0
		}
		if falls++; falls >= paneFalls {
			break
		}
		log.Print("the window went away: opening it again")
		time.Sleep(300 * time.Millisecond)
	}
	log.Print("the window does not hold: opening the page in the browser")
	<-n.ready
	if n.v == nil || n.page == "" {
		messageBox(0, "Nodo Estudio no pudo abrir su ventana. Actualiza el controlador de la tarjeta de video.", mbIconInfo)
		return
	}
	n.v.Loose()
	shell(n.page)
	n.inBrowser()
}

// inBrowser waits, with the page in a browser, until everything is over: nobody looks and nothing is on air.
func (n *native) inBrowser() {
	for gone := 0; gone < 60; time.Sleep(time.Second) {
		select {
		case <-n.quit:
			return
		default:
		}
		if gone++; n.v.Watched() || n.s.Live() {
			gone = 0
		}
	}
}

// attend is with a window from its start to its end, and says whether the person closed it.
func (n *native) attend(p *pane) bool {
	var h uintptr
	select {
	case h = <-p.hello:
		ownWindow(h)
	case <-p.done:
		return p.bye.Load()
	}
	select {
	case <-n.ready:
	case <-p.done:
		return p.bye.Load()
	}
	if n.fail != nil {
		p.tell(map[string]any{"fail": n.fail})
		<-p.done
		return true
	}
	n.d.enter(h)
	defer n.d.leave()
	p.tell(map[string]any{"sheets": n.sheets.name, "page": n.page != "", "large": n.large.name, "media": n.s.MediaDir()})
	ctx, cancel := context.WithCancel(n.ctx)
	defer cancel()
	fed := make(chan struct{})
	go func() {
		defer close(fed)
		n.v.Feed(ctx, p.look.Load, func(t estudio.Tick) bool {
			m := map[string]any{}
			if t.State != nil {
				m["state"] = t.State
			}
			if t.Levels != nil {
				m["levels"] = t.Levels
			}
			if t.Sheet != nil {
				m["sheet"] = n.sheets.put(t.Sheet)
			}
			if d := t.Drawn; d != nil {
				n.large.put(d.Picture)
				m["drawn"] = map[string]any{"n": d.N, "box": d.Box}
			}
			return p.tell(m)
		})
	}()
	select {
	case <-p.done:
	case <-n.quit:
		p.tell(map[string]bool{"quit": true})
		select {
		case <-p.done:
		case <-time.After(3 * time.Second): // it does not answer: it goes with this program, that closes its pipe
		}
		p.bye.Store(true)
	}
	cancel()
	<-fed
	return p.bye.Load()
}
