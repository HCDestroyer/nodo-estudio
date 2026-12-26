//go:build windows

package mixer

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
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

// With no mixer at the USB, the process says so and ends; with the mixer it would go on.
func TestTheProcessOfTheUSB(t *testing.T) {
	run := Child(func(ctx context.Context) *exec.Cmd {
		c := exec.CommandContext(ctx, os.Args[0])
		c.Env = append(os.Environ(), "MIXER_CHILD=1")
		return c
	})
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
