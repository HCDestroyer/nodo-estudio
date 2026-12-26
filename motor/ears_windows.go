package motor

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Where the sound of a source goes besides the program.
const (
	HearNothing = 0 // only to the program
	HearAlone   = 1 // only to the headphones
	HearBoth    = 2
)

// Hear says whether the sound of a source also goes to the headphones, or only to them.
func (s Source) Hear(how int) { call("obs_source_set_monitoring_type", uintptr(s), uintptr(how)) }

// SetEars chooses the headphones, by the id of a device of Windows.
func SetEars(d Device) {
	call("obs_set_audio_monitoring_device", uintptr(unsafe.Pointer(str(d.Name))), uintptr(unsafe.Pointer(str(d.ID))))
}

var (
	ole32          = windows.NewLazySystemDLL("ole32.dll")
	procCoCreate   = ole32.NewProc("CoCreateInstance")
	procCoFree     = ole32.NewProc("CoTaskMemFree")
	clsidEndpoints = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidEndpoints   = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
)

type object struct{ table *[8]uintptr }

func (o *object) call(n int, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(o.table[n], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return r
}

// DefaultSpeaker is the id of where Windows plays now; empty when there is nowhere. Any thread.
func DefaultSpeaker() string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err == nil || err == syscall.Errno(windows.S_FALSE) {
		defer windows.CoUninitialize()
	}
	const (
		inProcess  = 1
		render     = 0
		release    = 2
		getDefault = 4 // of the list of devices
		getID      = 5 // of a device
	)
	var all, dev *object
	if r, _, _ := procCoCreate.Call(uintptr(unsafe.Pointer(&clsidEndpoints)), 0, inProcess, uintptr(unsafe.Pointer(&iidEndpoints)), uintptr(unsafe.Pointer(&all))); r != 0 || all == nil {
		return ""
	}
	defer all.call(release)
	if all.call(getDefault, render, 0, uintptr(unsafe.Pointer(&dev))) != 0 || dev == nil {
		return ""
	}
	defer dev.call(release)
	var id *uint16
	if dev.call(getID, uintptr(unsafe.Pointer(&id))) != 0 || id == nil {
		return ""
	}
	defer procCoFree.Call(uintptr(unsafe.Pointer(id)))
	return windows.UTF16PtrToString(id)
}
