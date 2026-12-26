// Package motor drives libobs, the video library of OBS Studio, through its public C interface and without its window.
// Everything here runs on the engine's own thread (see Engine.Do) unless it says otherwise.
package motor

import (
	"fmt"
	"math"
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	lib   windows.Handle
	procs sync.Map // name -> address
)

// load opens obs.dll; its own libraries are next to it.
func load(bin string) error {
	h, err := windows.LoadLibraryEx(filepath.Join(bin, "obs.dll"), 0, windows.LOAD_WITH_ALTERED_SEARCH_PATH)
	if err != nil {
		return fmt.Errorf("obs.dll: %w", err)
	}
	lib = h
	return nil
}

func addr(name string) uintptr {
	if a, ok := procs.Load(name); ok {
		return a.(uintptr)
	}
	a, err := windows.GetProcAddress(lib, name)
	if err != nil {
		panic("libobs has no " + name)
	}
	procs.Store(name, a)
	return a
}

// call runs a function of the library. A float goes as f32: Windows passes the first four arguments in both kinds of
// register, and Go fills both.
//
//go:uintptrescapes
func call(name string, args ...uintptr) uintptr {
	r, _, _ := syscallN(addr(name), args...)
	return r
}

// yes is for functions that return a C bool: only the low byte means something.
//
//go:uintptrescapes
func yes(name string, args ...uintptr) bool {
	r, _, _ := syscallN(addr(name), args...)
	return r&0xff != 0
}

func f32(v float32) uintptr { return uintptr(math.Float32bits(v)) }

func flag(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// str is a C string of s that lives as long as the caller keeps the pointer.
func str(s string) *byte {
	b, err := windows.BytePtrFromString(s)
	if err != nil {
		b, _ = windows.BytePtrFromString("")
	}
	return b
}

func text(p uintptr) string {
	if p == 0 {
		return ""
	}
	return windows.BytePtrToString(*(**byte)(unsafe.Pointer(&p)))
}

// data makes settings of the library from JSON. The caller releases them.
func data(json string) uintptr {
	return call("obs_data_create_from_json", uintptr(unsafe.Pointer(str(json))))
}

func release(d uintptr) { call("obs_data_release", d) }

type vec2 struct{ x, y float32 }
