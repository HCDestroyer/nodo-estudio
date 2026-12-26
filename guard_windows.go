package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"nodo/estudio/estudio"
)

// How the program is opened to go on with what was cut: by the guard, or by Windows when it starts.
const (
	back    = "-retomar"
	atStart = "-arranque"
	turnsIn = "NODO_ESTUDIO_REGRESOS" // how many times in a row it was opened again
)

// What the guard allows.
const (
	beatEach  = time.Second
	frozen    = 25 * time.Second // on air without a beat: longer than anything the engine is known to take
	settled   = 5 * time.Minute  // after so long, a new fall is not the same one
	mostTurns = 5
)

// guardian is the other process, that opens this one again if it falls while on air.
type guardian struct {
	in   io.WriteCloser
	done chan struct{}
	stop context.CancelFunc
}

// watched starts the guard and tells it, each second, whether it is on air and that it is not frozen.
func watched(ctx context.Context, s *estudio.Studio) *guardian {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	c := exec.Command(exe, "guard", strconv.Itoa(os.Getpid()))
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS}
	in, err := c.StdinPipe()
	if err == nil {
		err = c.Start()
	}
	if err != nil {
		log.Printf("guard: %v", err)
		return nil
	}
	go func() { _ = c.Wait() }()
	ctx, stop := context.WithCancel(ctx)
	g := &guardian{in: in, done: make(chan struct{}), stop: stop}
	go func() {
		defer close(g.done)
		t := time.NewTicker(beatEach)
		defer t.Stop()
		var last uint64
		for live := false; ; {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
			n := s.Beats()
			if n == last {
				continue // it does not ask anything to a studio that may be frozen
			}
			last = n
			word := "idle\n"
			if live = s.Live(); live {
				word = "live\n"
			}
			if _, err := io.WriteString(in, word); err != nil {
				log.Printf("the guard went away: %v", err)
				return
			}
		}
	}()
	return g
}

// leave says goodbye: the person closed the program.
func (g *guardian) leave() {
	if g == nil {
		return
	}
	g.stop()
	<-g.done
	_, _ = io.WriteString(g.in, "bye\n")
	g.in.Close()
}

// guard is the other process. It hears the first one until it ends, and opens it again if it was on air.
func guard(args []string) {
	if len(args) != 1 {
		return
	}
	pid, err := strconv.ParseUint(args[0], 10, 32)
	if err != nil {
		return
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	began := time.Now()
	words := make(chan string)
	go func() {
		defer close(words)
		for r := bufio.NewScanner(os.Stdin); r.Scan(); {
			words <- r.Text()
		}
	}()
	why := hear(words, time.NewTicker(beatEach).C, time.Now)
	if why == "" {
		return
	}
	note(why)
	if why == "frozen" {
		_ = windows.TerminateProcess(h, 3)
	}
	if e, _ := windows.WaitForSingleObject(h, 15_000); e != windows.WAIT_OBJECT_0 { // Windows may be writing its report
		_ = windows.TerminateProcess(h, 3)
		_, _ = windows.WaitForSingleObject(h, 15_000)
	}
	turns, _ := strconv.Atoi(os.Getenv(turnsIn))
	if time.Since(began) > settled {
		turns = 0
	}
	if turns >= mostTurns {
		note("it falls again and again: it stays closed")
		return
	}
	time.Sleep(time.Duration(turns) * 2 * time.Second)
	exe, err := os.Executable()
	if err != nil {
		return
	}
	c := exec.Command(exe, back)
	c.Env = append(os.Environ(), turnsIn+"="+strconv.Itoa(turns+1))
	c.Dir = filepath.Dir(exe)
	if err := c.Start(); err != nil {
		note(err.Error())
	}
}

// hear follows the words of the program until it goes away. It says why it has to be opened again, or nothing.
func hear(words <-chan string, tick <-chan time.Time, now func() time.Time) string {
	live := false
	last, looked := now(), now()
	for {
		select {
		case w, ok := <-words:
			last = now()
			switch {
			case !ok && live:
				return "fell"
			case !ok || w == "bye":
				return ""
			}
			live = w == "live"
		case <-tick:
			t := now()
			if t.Sub(looked) > 5*beatEach { // the computer slept: the program did too
				last = t
			}
			looked = t
			if live && t.Sub(last) > frozen {
				return "frozen"
			}
		}
	}
}

// note writes in a log of its own: the program's is moved when it opens.
func note(what string) {
	f, err := os.OpenFile(filepath.Join(home(), "regresos.txt"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > 256<<10 {
		_ = f.Truncate(0)
	}
	_, _ = f.WriteString(time.Now().Format("2006-01-02 15:04:05 ") + strings.TrimSpace(what) + "\n")
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// startup makes Windows open the program when this person comes in, or not.
func startup(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue("NodoEstudio"); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue("NodoEstudio", `"`+exe+`" `+atStart)
}
