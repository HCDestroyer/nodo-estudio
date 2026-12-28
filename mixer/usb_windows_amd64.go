package mixer

import (
	"context"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The component is COM: an object is a pointer to a table of functions. The numbers are the places in those tables, from the
// interface definition that Blackmagic publishes with its program.
var (
	classDiscovery = windows.GUID{Data1: 0x3EFEA8DB, Data2: 0x282F, Data3: 0x4C23, Data4: [8]byte{0xB2, 0x18, 0xFC, 0x8A, 0x2F, 0xF0, 0x86, 0x1E}}
	iidDiscovery   = windows.GUID{Data1: 0x00EED297, Data2: 0xE1B5, Data3: 0x407A, Data4: [8]byte{0xAE, 0x96, 0x6C, 0xB9, 0x3D, 0x33, 0xB7, 0xF2}}
	iidInputs      = windows.GUID{Data1: 0x759CFA56, Data2: 0xDE34, Data3: 0x43C6, Data4: [8]byte{0x8E, 0x85, 0xA8, 0xB4, 0x10, 0x8A, 0x7E, 0x80}}
	iidBlocks      = windows.GUID{Data1: 0x488EE33F, Data2: 0xBEDB, Data3: 0x46DA, Data4: [8]byte{0x9E, 0xF9, 0x5B, 0xE2, 0xF5, 0x70, 0xD7, 0x59}}

	ole32              = windows.NewLazySystemDLL("ole32.dll")
	procCreateInstance = ole32.NewProc("CoCreateInstance")
	oleaut32           = windows.NewLazySystemDLL("oleaut32.dll")
	procSysAlloc       = oleaut32.NewProc("SysAllocString")
	procSysFree        = oleaut32.NewProc("SysFreeString")
)

const (
	release        = 2
	next           = 3 // of the iterators
	connectTo      = 3
	productName    = 3
	createIterator = 48
	addCallback    = 49

	portType     = 3
	availability = 4
	longName     = 8
	inputID      = 21

	getProgram   = 3
	setProgram   = 4
	getPreview   = 5
	setPreview   = 6
	performAuto  = 10
	performCut   = 11
	inTransition = 12

	portExternal = 0x6578746E // 'extn'
	portBlack    = 0x626C616B // 'blak'
	portStill    = 0x6D70666C // 'mpfl'
	toTheFirst   = 1          // it can go on the first row

	failNone, failOld, failCorrupt  = 0x63666E72, 0x63666966, 0x63666364
	failStateSync, failStateTimeout = 0x63667373, 0x63667374
)

type object struct{ table *[64]uintptr }

//go:uintptrescapes
func (o *object) call(at int, args ...uintptr) uint32 {
	r, _, _ := syscall.SyscallN(o.table[at], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return uint32(r)
}

func (o *object) text(at int) string {
	var p *uint16
	if o.call(at, uintptr(unsafe.Pointer(&p))) != 0 || p == nil {
		return ""
	}
	defer procSysFree.Call(uintptr(unsafe.Pointer(p)))
	return strings.TrimSpace(windows.UTF16PtrToString(p))
}

// each goes through a list of the mixer.
func (o *object) each(iid *windows.GUID, f func(*object) (more bool)) {
	o.eachAt(createIterator, iid, f)
}

// eachAt does it with the place that gives the list in that object.
func (o *object) eachAt(list int, iid *windows.GUID, f func(*object) (more bool)) {
	var it *object
	if o.call(list, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&it))) != 0 || it == nil {
		return
	}
	defer it.call(release)
	for more := true; more; {
		var x *object
		if it.call(next, uintptr(unsafe.Pointer(&x))) != 0 || x == nil {
			return
		}
		more = f(x)
	}
}

var earTable [4]uintptr

type ear struct {
	table *[4]uintptr
	gone  atomic.Uint32
}

// USB talks with the mixer plugged to this computer, through Blackmagic's component, until ctx ends or it goes away. It is
// meant to run in a process of its own: what the component does wrong must not reach the program on air.
func USB(ctx context.Context, orders <-chan Order, tell func(State)) error {
	end := make(chan error, 1)
	go func() { end <- component(ctx, "", orders, tell) }() // the first thread may be already prepared for windows
	return <-end
}

// component with no address looks only at the USB.
func component(ctx context.Context, address string, orders <-chan Order, tell func(State)) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err != nil && err != syscall.Errno(1) { // already done
		return ErrDriver
	}
	defer windows.CoUninitialize()
	var find, sw, me *object
	if r, _, _ := procCreateInstance.Call(uintptr(unsafe.Pointer(&classDiscovery)), 0, windows.CLSCTX_INPROC_SERVER, uintptr(unsafe.Pointer(&iidDiscovery)), uintptr(unsafe.Pointer(&find))); uint32(r) != 0 || find == nil {
		return ErrDriver
	}
	defer find.call(release)
	a, _ := windows.UTF16PtrFromString(address)
	at, _, _ := procSysAlloc.Call(uintptr(unsafe.Pointer(a)))
	defer procSysFree.Call(at)
	var why uint32
	if find.call(connectTo, at, uintptr(unsafe.Pointer(&sw)), uintptr(unsafe.Pointer(&why))) != 0 || sw == nil {
		switch why {
		case failOld, failCorrupt, failStateSync, failStateTimeout:
			return ErrOther
		}
		return ErrNone
	}
	defer sw.call(release)
	e := &ear{table: &earTable}
	defer runtime.KeepAlive(e)
	sw.call(addCallback, uintptr(unsafe.Pointer(e)))
	defer sw.call(addCallback+1, uintptr(unsafe.Pointer(e)))
	sw.each(&iidBlocks, func(o *object) bool { me = o; return false })
	if me == nil {
		return ErrOther
	}
	defer me.call(release)
	st := State{Model: sw.text(productName), Stills: noStills()}
	var told State
	ears := openSounds(sw)
	defer func() { ears.close() }()
	store := openStore(sw)
	defer store.close()
	look := time.NewTicker(40 * time.Millisecond)
	defer look.Stop()
	for i := 0; ; i++ {
		if e.gone.Load() != 0 {
			return ErrLost
		}
		if i%50 == 0 { // names change seldom
			st.Inputs = inputs(sw)
			ears.close()
			ears = openSounds(sw)
		}
		if i%5 == 0 {
			st.Sounds = sounds(ears.look(), st.Inputs)
		}
		store.look(&st)
		var program, preview int64
		var moving int32
		if me.call(getProgram, uintptr(unsafe.Pointer(&program))) != 0 || me.call(getPreview, uintptr(unsafe.Pointer(&preview))) != 0 {
			return ErrLost
		}
		me.call(inTransition, uintptr(unsafe.Pointer(&moving)))
		st.Program, st.Preview, st.Moving = int(program), int(preview), moving != 0
		if !same(told, st) {
			told = st.clone()
			tell(told)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case o, ok := <-orders:
			if !ok {
				return nil
			}
			if !o.fits(&st) {
				continue
			}
			switch o.Do {
			case Program:
				me.call(setProgram, uintptr(o.Input))
			case Preview:
				me.call(setPreview, uintptr(o.Input))
			case Cut:
				me.call(performCut)
			case Auto:
				me.call(performAuto)
			case Hear, Volume:
				ears.order(o)
				st.Sounds = sounds(ears.look(), st.Inputs)
			default:
				store.order(o, &st)
			}
		case <-look.C:
		}
	}
}

func inputs(sw *object) []Input {
	var out []Input
	sw.each(&iidInputs, func(o *object) bool {
		defer o.call(release)
		var id int64
		var kind, where uint32
		o.call(inputID, uintptr(unsafe.Pointer(&id)))
		o.call(portType, uintptr(unsafe.Pointer(&kind)))
		o.call(availability, uintptr(unsafe.Pointer(&where)))
		if where&toTheFirst != 0 {
			out = append(out, Input{ID: int(id), Name: o.text(longName), Camera: kind == portExternal, Kind: map[uint32]string{portBlack: Black, portStill: Still}[kind]})
		}
		return true
	})
	return out
}
