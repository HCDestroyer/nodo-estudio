//go:build windows

package mixer

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestMain(m *testing.M) {
	if os.Getenv("MIXER_CHILD") != "" {
		runtime.LockOSThread()
		_ = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) // as the window leaves the first thread
		Serve(os.Stdin, os.Stdout, USB)
		return
	}
	os.Exit(m.Run())
}

// usbProcess speaks with the mixer as the studio does: in a process apart.
var usbProcess = Child(func(ctx context.Context) *exec.Cmd {
	c := exec.CommandContext(ctx, os.Args[0])
	c.Env = append(os.Environ(), "MIXER_CHILD=1")
	c.Stderr = os.Stderr
	return c
})

// With no mixer at the USB, the process says so and ends; with the mixer it would go on.
func TestTheProcessOfTheUSB(t *testing.T) {
	run := usbProcess
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	began := time.Now()
	err := run(ctx, make(chan Order), func(s State) { t.Logf("there is one: %+v", s); cancel() })
	t.Logf("%v in %v", err, time.Since(began).Round(time.Millisecond))
	if _, bad := os.Stat(`C:\Program Files (x86)\Blackmagic Design\Blackmagic ATEM Switchers\BMDSwitcherAPI64.dll`); bad == nil && errors.Is(err, ErrDriver) {
		t.Error("the component is installed and it does not open")
	}
	if !errors.Is(err, ErrNone) && !errors.Is(err, ErrDriver) && !errors.Is(err, context.Canceled) {
		t.Errorf("%v", err)
	}
}

// The component against a mixer by the network, to try its calls: ATEM=address go test -run Component -v ./mixer
func TestComponentByTheNetwork(t *testing.T) {
	to := os.Getenv("ATEM")
	if to == "" {
		t.Skip("no ATEM")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err := component(ctx, to, make(chan Order), func(s State) { t.Logf("%+v", s); cancel() })
	t.Log(err)
}

// The sound of a real mixer, by USB or, with ATEM=address, by the network: ATEM_SONIDO=1 go test -run RealSound -v ./mixer
// Each input changes for a moment and stays as it was.
func TestRealSound(t *testing.T) {
	if os.Getenv("ATEM_SONIDO") == "" {
		t.Skip("no mixer")
	}
	run := func(ctx context.Context, orders <-chan Order, tell func(State)) error {
		return component(ctx, "", orders, tell)
	}
	if to := os.Getenv("ATEM"); to != "" {
		run = func(ctx context.Context, orders <-chan Order, tell func(State)) error {
			return Net(ctx, to, orders, tell)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	orders, told := make(chan Order, 8), make(chan State, 1000)
	go func() { _ = run(ctx, orders, func(s State) { told <- s }) }()
	first := <-told
	for len(first.Sounds) == 0 {
		first = <-told
	}
	ask := func(want Sound, os ...Order) {
		t.Helper()
		began := time.Now()
		for _, o := range os {
			orders <- o
		}
		var got Sound
		for {
			select {
			case s := <-told:
				got = s.Sounds[slices.IndexFunc(s.Sounds, func(x Sound) bool { return x.Input == want.Input })]
				if got == want {
					t.Logf("%+v in %v", got, time.Since(began).Round(time.Millisecond))
					return
				}
			case <-time.After(2 * time.Second):
				t.Errorf("it stays in %+v, not %+v", got, want)
				return
			}
		}
	}
	for _, was := range first.Sounds {
		t.Logf("it was %+v", was)
		x := was
		x.How, x.Volume = SoundOn, -12.5
		if was.Follows {
			x.How = SoundFollow
		}
		ask(x, Order{Do: Hear, Input: x.Input, How: x.How}, Order{Do: Volume, Input: x.Input, DB: x.Volume})
		ask(was, Order{Do: Hear, Input: x.Input, How: was.How}, Order{Do: Volume, Input: x.Input, DB: was.Volume})
	}
}

// A picture to a real mixer, by USB or, with ATEM=address, by the network: ATEM_IMAGEN=file go test -run RealStill -v ./mixer
// With ATEM_VER=seconds it stays that long as the still on air, and then over the camera; at the end all is as it was.
func TestRealStill(t *testing.T) {
	file := os.Getenv("ATEM_IMAGEN")
	if file == "" {
		t.Skip("no mixer")
	}
	run := func(ctx context.Context, orders <-chan Order, tell func(State)) error {
		return component(ctx, "", orders, tell)
	}
	if to := os.Getenv("ATEM"); to != "" {
		run = func(ctx context.Context, orders <-chan Order, tell func(State)) error {
			return Net(ctx, to, orders, tell)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	orders, told := make(chan Order, 8), make(chan State, 5000)
	end := make(chan error, 1)
	go func() { end <- run(ctx, orders, func(s State) { told <- s }) }()
	defer func() { cancel(); t.Log("the end: ", <-end) }()
	var now State
	until := func(what string, ok func(State) bool) bool {
		t.Helper()
		began := time.Now()
		for !ok(now) {
			select {
			case now = <-told:
			case <-time.After(15 * time.Second):
				t.Errorf("not in time: %s: %+v", what, now.Stills)
				return false
			}
		}
		t.Logf("%s in %v", what, time.Since(began).Round(time.Millisecond))
		return true
	}
	if !until("its pictures", func(s State) bool { return s.Stills.Room > 0 && s.Program > 0 }) {
		return
	}
	was := now
	t.Logf("%+v program %d preview %d", was.Stills, was.Program, was.Preview)
	n := was.Stills.Free()
	has := func(s State) bool { return slices.Contains(s.Stills.Kept, Kept{n, "Nodo prueba"}) }
	see, _ := strconv.Atoi(os.Getenv("ATEM_VER"))
	orders <- Order{Do: Load, File: file, Name: "Nodo prueba", Where: WhereFull}
	if !until("it goes", func(s State) bool { return s.Stills.Sending >= 0 }) || !until("it is there", func(s State) bool { return s.Stills.Sending < 0 && (has(s) || s.Stills.Failed) }) {
		return
	}
	defer func() {
		orders <- Order{Do: Choose, Input: max(was.Stills.Chosen, 0)}
		orders <- Order{Do: Drop, Input: n}
		until("all as it was", func(s State) bool {
			return !has(s) && s.Stills.Chosen == was.Stills.Chosen && s.Stills.Over == was.Stills.Over && s.Program == was.Program && slices.Equal(s.Stills.Kept, was.Stills.Kept)
		})
	}()
	if now.Stills.Failed || !until("chosen", func(s State) bool { return s.Stills.Chosen == n }) {
		t.Error("it did not arrive")
		return
	}
	if see == 0 {
		return
	}
	orders <- Order{Do: Program, Input: firstPlayer}
	until("the still on air", func(s State) bool { return s.Program == firstPlayer })
	time.Sleep(time.Duration(see) * time.Second)
	orders <- Order{Do: Program, Input: was.Program}
	orders <- Order{Do: Over, On: true}
	until("over the camera", func(s State) bool { return s.Stills.Over && s.Program == was.Program })
	time.Sleep(time.Duration(see) * time.Second)
	orders <- Order{Do: Over}
	until("it left", func(s State) bool { return !s.Stills.Over })
	time.Sleep(1500 * time.Millisecond)
}

// The few instructions the component calls: it leaves a mark only when the mixer goes away.
func TestTheEarHears(t *testing.T) {
	e := &ear{table: &earTable}
	o := (*object)(unsafe.Pointer(e))
	call := func(at int, args ...uintptr) uint32 {
		r, _, _ := syscall.SyscallN(earTable[at], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
		return uint32(r)
	}
	var me *object
	if r := call(0, 0, uintptr(unsafe.Pointer(&me))); r != 0 || me != o || call(1) != 1 || call(2) != 1 {
		t.Errorf("who it is: %x %p", r, me)
	}
	if call(3, 0x70676943, 0); e.gone.Load() != 0 {
		t.Error("any event is taken as the end")
	}
	if call(3, 0x73656469, 0); e.gone.Load() != 1 {
		t.Error("it does not hear that the mixer went away")
	}
}
