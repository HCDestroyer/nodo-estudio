//go:build windows

// Command nodo-estudio is a live studio for one computer.
//
//	nodo-estudio                      open its window
//	nodo-estudio serve -listen addr   only its page, for a browser of this computer
//	nodo-estudio version
//
// It must be in the engine's bin/64bit: the video library looks for its helpers next to the program.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/windows"

	"nodo/estudio/estudio"
	"nodo/estudio/film"
	"nodo/estudio/machine"
	"nodo/estudio/mixer"
	"nodo/estudio/web"
)

var version = "dev"

// tellPage, only in a build for tests, is the file where the window says the address of its page.
var tellPage string

func main() {
	if len(os.Args) < 2 {
		window()
		return
	}
	switch os.Args[1] {
	case "serve":
		serve(os.Args[2:])
	case "guard": // looks after the one that opened it
		guard(os.Args[2:])
	case back, atStart:
		window()
	case "atem": // the mixer by USB, in a process of its own
		mixer.Serve(os.Stdin, os.Stdout, mixer.USB)
	case "film": // makes an animation again for the graphics, in a process of its own
		if r, err := root(); err == nil {
			film.Serve(filepath.Join(r, "bin", "64bit"), os.Args[2:], os.Stdout)
		}
	case "version":
		fmt.Println(version)
	default:
		fmt.Fprintln(os.Stderr, "usage: nodo-estudio [serve | version]")
		os.Exit(2)
	}
}

// home is where the settings, the engine's things and the log go.
func home() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "NodoEstudio")
}

// root is the engine's folder: this program is in its bin/64bit.
func root() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(exe))), nil
}

func open(dir string) (*estudio.Studio, error) {
	r, err := root()
	if err != nil {
		return nil, err
	}
	return estudio.Open(estudio.Options{Root: r, Data: filepath.Join(dir, "motor"), Settings: filepath.Join(dir, "estudio.json"), USB: mixer.Child(usb), Film: makeFilm, Startup: startup, Host: machine.LookHost, Version: version, UI: web.UI(), Log: func(s string) { log.Print(s) }})
}

func usb(ctx context.Context) *exec.Cmd {
	exe, _ := os.Executable()
	c := exec.CommandContext(ctx, exe, "atem")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}

// makeFilm gives way to the program, that may be on air.
func makeFilm(ctx context.Context, from, to string, turn int) *exec.Cmd {
	exe, _ := os.Executable()
	c := exec.CommandContext(ctx, exe, "film", from, to, strconv.Itoa(turn))
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.BELOW_NORMAL_PRIORITY_CLASS}
	return c
}

// secret is what a log must not keep: people send it when something fails.
var secret = regexp.MustCompile(`(?i)(passphrase|streamid|key|pass|password|token|secret|cid|sig|signature)=[^&\s"']+`)

// login is the name and password that some addresses have.
var login = regexp.MustCompile(`(\w+://)[^/\s"'@]+:[^/\s"'@]*@`)

type quiet struct{ w io.Writer }

func (q quiet) Write(b []byte) (int, error) {
	_, err := q.w.Write(login.ReplaceAll(secret.ReplaceAll(b, []byte("$1=…")), []byte("$1…@")))
	return len(b), err
}

// logsKept is how many logs of before stay: what explains a cut is looked for days later, with the program opened again.
const logsKept = 6

// oldLog is the name of a log of before; 1 is the last one.
func oldLog(dir string, n int) string {
	if n == 1 {
		return filepath.Join(dir, "registro-anterior.txt")
	}
	return filepath.Join(dir, fmt.Sprintf("registro-anterior-%d.txt", n))
}

// logTo keeps this run's log and some of the ones before.
func logTo(dir string) {
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	file := filepath.Join(dir, "registro.txt")
	if _, err := os.Stat(file); err == nil {
		for n := logsKept; n > 1; n-- {
			_ = os.Rename(oldLog(dir, n-1), oldLog(dir, n))
		}
		_ = os.Rename(file, oldLog(dir, 1))
	}
	if f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		log.SetOutput(quiet{f})
	}
	log.Printf("Nodo Estudio %s", version)
}

func newServer(h http.Handler) *http.Server {
	return &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
}

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	dir := fs.String("dir", home(), "where the settings are")
	at := fs.String("listen", "127.0.0.1:0", "address of the page (only this computer can open it)")
	_ = fs.Parse(args)
	logTo(*dir)
	s, err := open(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "nodo-estudio:", err)
		os.Exit(1)
	}
	defer s.End()
	defer s.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	ln, err := net.Listen("tcp", *at)
	if err != nil {
		fmt.Fprintln(os.Stderr, "nodo-estudio:", err)
		return
	}
	v := estudio.NewServer(s, web.UI(), nil)
	defer v.Close()
	srv := newServer(v)
	defer context.AfterFunc(ctx, func() { srv.Close() })()
	fmt.Println(v.Enter(ln.Addr().String()))
	_ = srv.Serve(ln)
}
