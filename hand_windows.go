package main

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procGetMessage      = user32.NewProc("GetMessageW")
	procDispatchMessage = user32.NewProc("DispatchMessageW")
	procPostThread      = user32.NewProc("PostThreadMessageW")
	procPeekMessage     = user32.NewProc("PeekMessageW")
)

// hand is a thread with windows of its own: Windows wants each one attended by the thread that made it.
type hand struct {
	id   uint32
	work chan func()
}

const wmWork = 0x8000 // WM_APP

func newHand() *hand {
	h := &hand{work: make(chan func(), 64)}
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread() // for good: it ends with the program
		h.id = windows.GetCurrentThreadId()
		var msg struct {
			hwnd    uintptr
			message uint32
			wp, lp  uintptr
			time    uint32
			x, y    int32
			private uint32
		}
		// Its address is taken in each call, and never kept: that keeps it in one place. Kept as a number, Windows would go on
		// writing where the stack was before it grew.
		procPeekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0) // so that the thread has where to receive
		close(ready)
		for {
			if r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0); int32(r) <= 0 {
				return
			}
			if msg.hwnd == 0 && msg.message == wmWork {
				for more := true; more; {
					select {
					case f := <-h.work:
						f()
					default:
						more = false
					}
				}
				continue
			}
			procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()
	<-ready
	return h
}

// Dispatch runs f on that thread, without waiting for it.
func (h *hand) Dispatch(f func()) {
	h.work <- f
	procPostThread.Call(uintptr(h.id), wmWork, 0, 0)
}
